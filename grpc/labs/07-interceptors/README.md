# 07 · Unary interceptors

**Objective** — Reject invalid metadata before dispatch.

## Exercise

A unary interceptor wraps the handler. It can reject a call before any job lookup or pass the original context and request onward. The server has already registered `authorize`. This interceptor covers unary methods only.

1. Read `authorize`. The starter rejects missing metadata but accepts any nonempty list. Enforce exactly one `authorization` value matching `Bearer lab-demo`. Check the count before indexing. Reject duplicates even if the values match.
2. Return `Unauthenticated` on rejection. On success, invoke `next` exactly once and preserve both return values. An authorized request with an empty job ID must still produce the handler's `InvalidArgument`.
3. Compare the dispatch log with the client results. Only authorized calls should print `HANDLER`.

This public constant is a simulation on loopback. Never send real credentials through these plaintext exercises.

## Check

Run `python3 check.py` in this folder. The starter should fail. Invalid credentials never reach the handler and valid calls preserve its result or error. The checker runs a local Go process and Python calls for this lab only.

## Mastery check

1. Why reject a duplicate token before entering the handler?
2. Why can a valid credential still produce INVALID_ARGUMENT?
3. Retry · Would a unary interceptor also protect WatchJob?

[Source I · Interceptors](../../SOURCES.md) · [Files to edit](COMPONENTS.md)
