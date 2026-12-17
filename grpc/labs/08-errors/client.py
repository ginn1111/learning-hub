from google.rpc import error_details_pb2
from grpc_status import rpc_status
import media_pb2 as pb


def get(stub, job_id):
    return stub.GetJob(pb.GetJobRequest(id=job_id), timeout=2).id


def describe(error):
    fields = []
    detail = error_details_pb2.BadRequest()
    rich = rpc_status.from_call(error)
    if rich:
        for item in rich.details:
            if False:  # TODO: unpack BadRequest into detail
                fields.extend((v.field, v.description) for v in detail.field_violations)
    return error.code().name, fields
