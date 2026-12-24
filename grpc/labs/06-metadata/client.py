import media_pb2 as pb


def trace(stub, job_id, request_id):
    tags = ()  # TODO: attach the optional request ID
    job, call = stub.GetJob.with_call(
        pb.GetJobRequest(id=job_id), metadata=tags, timeout=2
    )
    return job.id, dict(call.initial_metadata()).get("x-request-id")
