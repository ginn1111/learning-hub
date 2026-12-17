import argparse
from collections import deque
import importlib.util
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from threading import Condition, Event, Thread
import time

ROOT = Path(__file__).resolve().parents[2]


class Logs:
    def __init__(self, stream):
        self.rows = deque(maxlen=100)
        self.cv = Condition()
        Thread(target=self.read, args=(stream,), daemon=True).start()

    def read(self, stream):
        with stream:
            for line in stream:
                with self.cv:
                    self.rows.append(line.strip())
                    self.cv.notify_all()

    def match(self, prefix, seconds):
        with self.cv:
            def find():
                return next((line for line in self.rows if line.startswith(prefix)), None)
            self.cv.wait_for(find, timeout=seconds)
            return find()


def main(stage, starter):
    parser = argparse.ArgumentParser()
    parser.add_argument("candidate", type=Path, default=starter, nargs="?")
    path = parser.parse_args().candidate.resolve()
    venv = ROOT / ".venv"
    py = venv / "bin/python"
    if not py.is_file() or not (ROOT / "generated/media_pb2.py").is_file():
        print("Run make setup in the topic root first.", file=sys.stderr)
        return 2
    if Path(sys.prefix).resolve() != venv.resolve():
        os.execv(py, [str(py), *sys.argv])
    import grpc
    spec = importlib.util.spec_from_file_location("learner_client", path / "client.py")
    client = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(client)
    with tempfile.TemporaryDirectory(prefix="grpc-check-") as work:
        binary = Path(work) / "server"
        result = subprocess.run(["go", "build", "-mod=readonly", "-buildvcs=false", "-o", str(binary),
                                 str(path / "main.go")], cwd=ROOT)
        if result.returncode:
            return 2
        with subprocess.Popen([str(binary)], stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                              text=True) as proc:
            try:
                logs = Logs(proc.stdout)
                address = logs.match("LISTEN ", 5)
                if not address:
                    print("Expected LISTEN and a loopback address; server did not report one.")
                    return 2
                with grpc.insecure_channel(address.split(maxsplit=1)[1]) as channel:
                    grpc.channel_ready_future(channel).result(timeout=4)
                    return check(stage, client, client.rpc.MediaLabStub(channel), logs, grpc)
            finally:
                proc.terminate()
                try:
                    proc.wait(timeout=2)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait()


def check(stage, client, stub, logs, grpc):
    fails = 0

    def compare(label, wanted, operation):
        nonlocal fails
        try:
            actual = operation()
        except grpc.RpcError as exc:
            actual = exc.code().name
        except (StopIteration, AttributeError) as exc:
            actual = type(exc).__name__
        ok = actual == wanted
        fails += not ok
        print(f"{'PASS' if ok else 'FAIL'} {label}: expected {wanted!r}; got {actual!r}", flush=True)

    for job_id in ("clip-42", "preview"):
        compare("unary job ID", job_id, lambda: client.get_job(stub, job_id).id)
    if stage >= 2:
        compare("progress in order", [0, 25, 50, 75, 100],
                lambda: [p.percent for p in client.watch_job(stub, "clip-42")])
        def invalid_job():
            received = []
            try:
                for update in client.watch_job(stub, ""):
                    received.append(update.percent)
            except grpc.RpcError as exc:
                return received, exc.code().name
            return received, "OK"
        compare("empty ID (updates, status)", ([], "INVALID_ARGUMENT"), invalid_job)
    if stage >= 3:
        def summary(parts):
            result = client.upload(stub, iter(parts))
            return result.chunks, result.total_bytes
        compare("binary upload (chunks, bytes)", (3, 6), lambda: summary([b"abc", bytes([195, 169]), bytes([255])]))
        compare("empty upload (chunks, bytes)", (0, 0), lambda: summary([]))
    if stage >= 4:
        def interleave():
            first_seen = Event()

            def outgoing():
                yield "one"
                if first_seen.wait(3):  # Longer than the RPC timeout.
                    yield "two"

            call = client.chat(stub, outgoing())
            try:
                first = next(call).text
                first_seen.set()
                return [first, *(msg.text for msg in call)]
            finally:
                first_seen.set()
                call.cancel()
        compare("bidi before client half-close", ["echo: one", "echo: two"], interleave)
    if stage >= 5:
        compare("slow unary with enough time", "clip-42",
                lambda: client.get_job(stub, "clip-42", delay_ms=40, timeout=2).id)
        compare("client deadline", "DEADLINE_EXCEEDED",
                lambda: client.get_job(stub, "clip-42", delay_ms=2500, timeout=0.25).id)
        compare("Go stops deadline work", "STOP get", lambda: logs.match("STOP get", 1))

        def cancel():
            call = client.watch_job(stub, "clip-42", interval_ms=2500)
            try:
                first = next(call).percent
                time.sleep(0.05)
                call.cancel()
                try:
                    next(call)
                except grpc.RpcError as exc:
                    return first, exc.code().name
                return first, "STREAM_CONTINUED"
            finally:
                call.cancel()
        compare("client cancellation", (0, "CANCELLED"), cancel)
        compare("Go stops cancelled work", "STOP watch", lambda: logs.match("STOP watch", 1))
    print(f"{'PASS' if not fails else 'FAIL'} Lab {stage:02d}: {fails} failing checks")
    return int(bool(fails))
