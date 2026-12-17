# 01 · Contract and unary RPC

**Objective:** Trace one request from Python to Go and one response back. Think of a REST endpoint such as GET /jobs/{id}, but both sides work from a generated contract.

1. Read the GetJob RPC and its two message types in ../../proto/media.proto. Find the field number attached to id. It identifies the field on the wire; it is not a value or an array index.
2. In client.py, use the supplied job_id to create GetJobRequest instead of using a constant. The generated stub sends the request on the channel.
3. In main.go, return the ID from the received request, not a constant. The generated Go server interface calls your handler; you write the handler.

Run **python3 check.py** from this folder. The checker starts a loopback Go server, calls it using this folder's Python client, and expects two different IDs to come back unchanged.

Optional manual run: use **go run -buildvcs=false main.go** here, copy the address following LISTEN, and in another terminal in this same folder run **../../.venv/bin/python client.py ADDRESS clip-42** (substitute the actual address). Stop the server with Ctrl+C.

Before reading the answer key: What should happen if you fix Go but leave Python sending its hard-coded ID? Which file links the generated Python call to the Go handler?

Retry question — If the Python stub is generated correctly but the server isn't running, is changing the proto the right first step?
