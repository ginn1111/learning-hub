# 06 · Refresh token rotation

**Goal** — Allow one refresh per token and detect reuse even when two requests arrive together. Start after the protected API lab. Assume client authentication already succeeded.

A refresh token goes to the authorization server. Rotation replaces it each time. The original and its replacements form a family. Reuse of a spent token is ambiguous, because a retry and a stolen copy can look alike. This lab uses strict family revocation. See [RFC 6749 §6](https://www.rfc-editor.org/rfc/rfc6749#section-6) and [RFC 9700 §4.14.2](https://www.rfc-editor.org/rfc/rfc9700#section-4.14.2).

## Implement

Edit only `Family.Rotate` in `task.go`. Each family has its own ID namespace. Assume small positive IDs and an initialized family.

1. Make the whole decision atomic. A Go mutex lets one caller enter at a time. Use `Lock` and defer `Unlock` on the same mutex.
2. Return zero without changes for a revoked family, wrong or empty client, unknown ID or time at or after expiry.
3. A valid current ID becomes spent. Initialize the map if needed. Increment Current and return its new value. Keep the original expiry, scope and audience fixed. The latter two are implicit here.
4. For a spent ID from the bound client before expiry, revoke this family and return zero. All descendants must then fail.

Run `python3 check.py`. Pass when both tests succeed. Explain why one successful response can still leave the family revoked.

## Mastery check

1. Why retain spent IDs after a successful rotation?
2. What happens if a client retries after losing a successful response?
3. Retry question — Why can two copies of the Go service defeat a process-local lock?

_Updated: 2026-12-24_
