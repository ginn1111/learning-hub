# 08 · Structured errors

**Objective** — Read field violations in Python from a Go status.

## Exercise

A client can branch on a status code and highlight a field using a typed detail. Human-readable message text can change. The richer error model carries serialized details in trailing metadata. The Go helper packs a `google.rpc.BadRequest` into a status. In Python, `rpc_status.from_call` reads it from a caught RPC error and may return None.

1. In Go, fix the switch so an empty string triggers the supplied validation detail. Preserve the field `id` and description `required`. Map the literal ID `missing` to `NotFound`. All other IDs round-trip.
2. In Python, replace the placeholder condition in `describe`. Each `item` is a protobuf Any. Its `Unpack` method takes the destination message and returns whether the type matches. Collect only matching violations.
3. Return the code name and a list of (field, description) pairs. An ordinary status with no details must produce an empty list. Avoid exposing internal exception text.

If the imports fail, rerun `make setup` in the grpc directory to install the two new dependencies.

## Check

Run `python3 check.py` in this folder. The starter should fail. Invalid input carries a typed field violation and an absent job returns NOT_FOUND. The checker runs a local Go process and Python calls for this lab only.

## Mastery check

1. Why give an empty ID and an unknown ID different codes?
2. Why unpack a typed detail instead of parsing the error message?
3. Retry · What happens when an ordinary status has no structured details?

[Source J · Error handling](../../SOURCES.md) · [Files to edit](COMPONENTS.md)
