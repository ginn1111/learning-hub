import grpc
import media_pb2 as pb


def get(stub, job_id):
    return stub.GetJob(pb.GetJobRequest(id=job_id), timeout=2).id


def connect(address, ca, key=None, cert=None):
    creds = grpc.ssl_channel_credentials(
        root_certificates=ca, private_key=key, certificate_chain=cert
    )
    return grpc.secure_channel(address, creds)
