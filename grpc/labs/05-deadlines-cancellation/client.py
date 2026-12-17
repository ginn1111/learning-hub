"""Python gRPC client functions for the checker and manual calls."""
import sys
from pathlib import Path

here = Path(__file__).resolve()
root = next(parent for parent in here.parents if (parent / "proto" / "media.proto").is_file())
sys.path.insert(0, str(root / "generated"))
import grpc
import media_pb2 as pb
import media_pb2_grpc as rpc


def get_job(stub, job_id, delay_ms=0, timeout=2):
    return stub.GetJob(pb.GetJobRequest(id=job_id, delay_ms=delay_ms), timeout=timeout)


def watch_job(stub, job_id, interval_ms=0, timeout=3):
    return stub.WatchJob(pb.WatchJobRequest(id=job_id, interval_ms=interval_ms), timeout=timeout)

def upload(stub, parts):
    return stub.Upload((pb.Chunk(data=part) for part in parts), timeout=2)

def chat(stub, texts):
    return stub.Chat((pb.ChatMessage(text=text) for text in texts), timeout=2)


if __name__ == "__main__":
    addr, job_id = sys.argv[1:3]
    with grpc.insecure_channel(addr) as channel:
        job = get_job(rpc.MediaLabStub(channel), job_id)
        print(job.id)
