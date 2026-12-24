import media_pb2 as pb


def get(stub, job_id):
    return stub.GetJob(pb.GetJobRequest(id=job_id), timeout=2).id


def start(stub, job_id, delay_ms):
    req = pb.GetJobRequest(id=job_id, delay_ms=delay_ms)
    return stub.GetJob.future(req, timeout=6)
