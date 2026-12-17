import media_pb2 as pb


def get(stub, job_id):
    return stub.GetJob(pb.GetJobRequest(id=job_id), timeout=2).id


def call(stub, job_id, tokens):
    tags = tuple(("authorization", token) for token in tokens)
    return stub.GetJob(pb.GetJobRequest(id=job_id), metadata=tags, timeout=2).id
