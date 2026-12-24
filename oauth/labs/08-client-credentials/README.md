# 08 · Authorize a background service

An indexer runs without a human session. A trusted authentication layer supplies Client and Authenticated. Registration supplies Confidential and Enabled. Only the grant and scope are request parameters.

Apply checks in order. Missing identity or failed authentication yields invalid_client. Public clients and clients without permission yield unauthorized_client. Any grant other than client_credentials yields unsupported_grant_type. Local policy permits exactly documents:read and requires explicit scope. Otherwise return invalid_scope. On success return service: followed by the client ID. Ignore User even if a caller sends it. Issue no refresh token in this profile.

## Check your work

Edit `Decide` in `task.go`. Run `python3 check.py` here. Every fixture must pass. Explain one denial or mistake the checker catches and add a new case in `fixtures/cases.json`.

## Mastery check

1. Whose permissions does the token represent?
2. Why require a confidential client?
3. Retry — How should a worker renew access?

Read RFC 6749 §§2.3, 4.4, 5.2 in the [source guide](../../SOURCES.md) after your first attempt.

_Updated: 2026-12-24_
