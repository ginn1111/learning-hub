# 06 · Metadata

**Objective** — Carry a request ID across a unary call.

## Exercise

Your media service receives several requests for the same clip. A request ID identifies one call even when the job ID stays the same. Metadata travels alongside the protobuf message. Request headers travel to Go and initial response headers travel back to Python. A single key can have several values.

1. In `trace`, build a sequence of key/value tuples for the call. Use lowercase `x-request-id` when an ID is supplied. Send no tag when it is absent. A one-element Python tuple needs a trailing comma.
2. In `GetJob`, inspect the values already read from the incoming context. Replace the empty header with a `metadata.Pairs` entry containing just the first value. Keep the guard and propagate header errors.
3. Leave the job ID unchanged. Python's `with_call` returns the response and the call object, so you can inspect the initial headers. Never store a request ID in a package global.

Try tracing two calls for `clip` with IDs `trace-a` and `trace-b`. The job is the same but each response must echo its own ID.

## Check

Run `python3 check.py` in this folder. The starter should fail. Two IDs stay separate, omission works and repeated keys follow the first-value rule. The checker runs a local Go process and Python calls for this lab only.

## Mastery check

1. Why can two calls for the same job have different request IDs?
2. What should the server do when there is no header?
3. Retry · If two values arrive for the same key, which one does this service echo?

[Source H · Metadata](../../SOURCES.md) · [Files to edit](COMPONENTS.md)
