import media_pb2 as pb


def trace(stub, job_id, request_id):
    tags = (("x-request-id", request_id),) if request_id else ()
    job, call = stub.GetJob.with_call(
        pb.GetJobRequest(id=job_id), metadata=tags, timeout=2
    )
    return job.id, dict(call.initial_metadata()).get("x-request-id")
