# 01 · Contract and unary RPC

**Objective:** After this lab you can trace one request from Python to Go and one response back through a shared contract.

**Purpose:** A unary RPC works like a REST endpoint such as `GET /jobs/{id}`. The difference is that both sides are generated from one `.proto` contract, so a typo in a field name is a build error, not a runtime surprise. Sources: Proto3 Language Guide (message types, field numbers) and the Go and Python Basics guides in [SOURCES.md](../../SOURCES.md).

## Task

1. Read the `GetJob` RPC and its two message types in `../../proto/media.proto`. Find the field number attached to `id`. It identifies the field on the wire; it is not a value or an array index.
2. In `client.py`, build `GetJobRequest` from the supplied `job_id` instead of a constant. The generated stub sends the request on the channel.
3. In `main.go`, return the ID from the received request, not a constant. The generated Go server interface calls your handler; you write the handler.
4. Run `python3 check.py` from this folder. It starts a loopback Go server, calls it with this folder's Python client, and expects two different IDs to come back unchanged.

Optional manual run: run `go run -buildvcs=false main.go` here and copy the address after `LISTEN`. Then, from this folder in another terminal, run `../../.venv/bin/python client.py ADDRESS clip-42`. Stop the server with Ctrl+C.

## Mastery check

1. What happens if you fix Go but leave Python sending its hard-coded ID?
2. Which file links the generated Python call to the Go handler?
3. Retry · The Python stub is generated correctly but the server isn't running. Is changing the proto the right first step?

_Updated: 2026-12-17_
