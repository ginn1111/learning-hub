# 03 · Checkpoint answers

1. The client checks state against a pending browser session. The authorization server checks the verifier against the saved challenge for that code.
2. A valid verifier proves possession again. Accepting the same code twice would allow duplicate issuance. Only one request may claim it.
3. Use a conditional update in a shared database transaction. Check all bindings and expiry, require an unused record and proceed only on exactly one returned row. Commit issuance and consumption together. Separate process-local flags cannot coordinate replicas.

_Updated: 2026-12-24_
