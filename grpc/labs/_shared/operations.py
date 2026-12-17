"""Run one operations exercise against a real loopback gRPC server."""
import argparse
from contextlib import contextmanager
import importlib.util
import os
from pathlib import Path
import socket
import subprocess as sp
import sys
import tempfile
import time

from check_common import Logs, ROOT


@contextmanager
def server(work, mode="plain"):
    with sp.Popen([work / "server"], cwd=work, env=dict(os.environ, MODE=mode),
                  stdout=sp.PIPE, stderr=sp.STDOUT, text=True) as proc:
        try:
            logs = Logs(proc.stdout)
            line = logs.match("LISTEN ", 5)
            if not line:
                raise RuntimeError("No listener. " + " ".join(logs.rows))
            yield line.split()[1], logs, proc
        finally:
            if proc.poll() is None:
                proc.kill()
            proc.wait()


def run(stage, here):
    parser = argparse.ArgumentParser()
    parser.add_argument("candidate", nargs="?", type=Path, default=here)
    path = parser.parse_args().candidate.resolve()
    py = ROOT / ".venv/bin/python"
    if not py.exists() or not (ROOT / "generated/media_pb2.py").exists():
        sys.exit("Run make setup from grpc/ first.")
    if Path(sys.prefix).resolve() != py.parent.parent.resolve():
        os.execv(py, [str(py), *sys.argv])
    sys.path.insert(0, str(ROOT / "generated"))
    try:
        import grpc
        import media_pb2 as pb
        from media_pb2_grpc import MediaLabStub
        spec = importlib.util.spec_from_file_location("learner", path / "client.py")
        client = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(client)
    except ModuleNotFoundError as exc:
        sys.exit(f"{exc}. Run make setup from grpc/ to refresh dependencies.")

    failures = 0

    def test(label, want, fn):
        nonlocal failures
        try:
            got = fn()
        except grpc.RpcError as exc:
            got = exc.code().name
        except sp.TimeoutExpired:
            got = "process still running"
        except Exception as exc:
            got = f"{type(exc).__name__} {exc}"
        ok = got == want
        failures += int(not ok)
        print("PASS" if ok else "FAIL", label, "expected", repr(want), "got", repr(got), flush=True)

    with tempfile.TemporaryDirectory(prefix="grpc-ops-") as tmp:
        work = Path(tmp)
        def build(src, name):
            sp.run(["go", "build", "-buildvcs=false", "-mod=readonly", "-o",
                    work / name, src], cwd=ROOT, check=True)
        build(path / "main.go", "server")
        if stage <= 8:
            with server(work) as (addr, logs, proc), grpc.insecure_channel(addr) as channel:
                stub = MediaLabStub(channel)
                if stage == 6:
                    for tag in ("trace-a", "trace-b", None):
                        test("round trip", ("clip", tag), lambda: client.trace(stub, "clip", tag))

                    def inspect_header():
                        _, call = stub.GetJob.with_call(pb.GetJobRequest(id="clip"),
                            metadata=(("x-request-id", "first"), ("x-request-id", "second")),
                            timeout=2)
                        return [v for k, v in call.initial_metadata() if k == "x-request-id"]
                    test("first value only", ["first"], inspect_header)
                elif stage == 7:
                    token = "Bearer lab-demo"
                    for label, tags in [("missing", []), ("wrong", ["Bearer wrong"]),
                                        ("duplicate", [token, token])]:
                        test(label, "UNAUTHENTICATED", lambda: client.call(stub, label, tags))
                    test("valid", "clip", lambda: client.call(stub, "clip", [token]))
                    test("propagate handler error", "INVALID_ARGUMENT", lambda: client.call(stub, "", [token]))
                    logs.match("HANDLER clip", 0.5)
                    with logs.cv:
                        logs.cv.wait_for(lambda: "HANDLER" in logs.rows, timeout=0.5)
                    test("only authorized calls reached handler", ["HANDLER clip", "HANDLER"],
                         lambda: [s for s in logs.rows if s.startswith("HANDLER")])
                else:
                    def describe(job):
                        try:
                            return client.get(stub, job)
                        except grpc.RpcError as exc:
                            return client.describe(exc)
                    test("success", "clip", lambda: describe("clip"))
                    test("missing job", ("NOT_FOUND", []), lambda: describe("missing"))
                    test("field violation", ("INVALID_ARGUMENT", [("id", "required")]), lambda: describe(""))
                    def wire():
                        from grpc_status import rpc_status
                        from google.rpc.error_details_pb2 import BadRequest
                        try:
                            stub.GetJob(pb.GetJobRequest(), timeout=2)
                        except grpc.RpcError as exc:
                            detail = BadRequest()
                            rich = rpc_status.from_call(exc)
                            if rich and rich.details and rich.details[0].Unpack(detail):
                                return exc.code().name, [(v.field, v.description) for v in detail.field_violations]
                    test("typed error on wire", ("INVALID_ARGUMENT", [("id", "required")]), wire)
        elif stage == 9:
            build(ROOT / "labs/_shared/certs.go", "issue")
            sp.run([work / "issue"], cwd=work, check=True)

            def secure(identity=None, root="ca", direct=False):
                ca = (work / (root + ".pem")).read_bytes()
                key = (work / (identity + ".key")).read_bytes() if identity else None
                cert = (work / (identity + ".pem")).read_bytes() if identity else None
                if direct:
                    channel = grpc.secure_channel(addr, grpc.ssl_channel_credentials(ca, key, cert))
                else:
                    channel = client.connect(addr, ca, key, cert)
                with channel:
                    return client.get(MediaLabStub(channel), "clip")

            with server(work, "tls") as (addr, logs, proc):
                test("TLS server identity", "clip", secure)
                test("untrusted server", "UNAVAILABLE", lambda: secure(root="other"))
            with server(work, "mtls") as (addr, logs, proc):
                test("mutual TLS", "clip", lambda: secure("client"))
                test("missing certificate", "UNAVAILABLE", lambda: secure(direct=True))
                test("foreign certificate", "UNAVAILABLE", lambda: secure("foreign", direct=True))
                test("trusted client after rejections", "clip", lambda: secure("client", direct=True))
        else:
            for job, delay in [("short", 700), ("stuck", 10000)]:
                with server(work) as (addr, logs, proc), grpc.insecure_channel(addr) as channel:
                    stub = MediaLabStub(channel)
                    call = client.start(stub, job, delay)
                    test("in flight", "ACTIVE " + job, lambda: logs.match("ACTIVE ", 3))
                    start = time.monotonic()
                    proc.terminate()
                    test("SIGTERM", "DRAINING", lambda: logs.match("DRAINING", 1))

                    def closed():
                        host, port = addr.split(":")
                        until = time.monotonic() + 0.4
                        while time.monotonic() < until:
                            try:
                                with socket.create_connection((host, int(port)), timeout=0.1):
                                    time.sleep(0.02)
                            except ConnectionRefusedError:
                                return True
                        return False
                    test("listener closed during drain", True, closed)
                    if job == "short":
                        test("active job finished", job, lambda: call.result(timeout=2).id)
                        test("completed normally", "DRAINED", lambda: logs.match("DRAINED", 0.5))
                        test("clean process exit", 0, lambda: proc.wait(timeout=0.5))
                    else:
                        test("clean process exit", 0, lambda: proc.wait(timeout=2.7))
                        elapsed = time.monotonic() - start
                        test("forced after budget", "FORCED", lambda: logs.match("FORCED", 0.2))
                        test("stuck call interrupted", "UNAVAILABLE", lambda: call.result(timeout=0.5))
                        test("bounded drain (1.5s plus tolerance)", True, lambda: proc.poll() is not None and 1.25 <= elapsed < 3)
    print("FAIL" if failures else "PASS", f"Lab {stage:02d}: {failures} failing checks")
    return int(bool(failures))
