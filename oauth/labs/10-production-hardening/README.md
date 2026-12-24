# 10 · Reduce secret exposure

Build a small preflight and audit policy. TLS, Loopback, LocalLab and Limited are trusted server decisions. Never derive them directly from incoming headers. Return block for plaintext except when both local lab mode and a loopback connection are confirmed. Next return throttle for a rate-limited caller. For allowed traffic emit only the registered route and status separated by one space. Use fmt.Sprintf with %s and %d. Allow /authorize, /token, /documents, /revoke and /introspect with status 100 through 599. Return drop to suppress other log events. Never append the query, headers or body.

This models the decisions. A deployment must also enforce transport security and rate limits outside the logging function. Complete the hardening review in INTEGRATION.md.

## Check your work

Edit `Decide` in `task.go`. Run `python3 check.py` here. Every fixture must pass. Explain one denial or mistake the checker catches and add a new case in `fixtures/cases.json`.

## Mastery check

1. Why exclude the query even on errors?
2. What might still log headers upstream?
3. Retry — Can a request header prove a loopback connection?

Read RFC 9700 §§2, 4.2–4.3, 4.13 and RFC 6750 §5 in the [source guide](../../SOURCES.md) after your first attempt.

_Updated: 2026-12-24_
