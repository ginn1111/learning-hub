# 03 · Bind a code to one client transaction

After Lab 02, you can check a registered callback. Now make one authorization code usable exactly once by the intended client. Work offline with a single record. No routes, database or tokens are needed.

## Trace the exchange

1. The Go client creates fresh random state and a separate random verifier for each connection. Keep both in the server-side session. A practical verifier is 32 random bytes encoded as unpadded base64url.
2. The browser carries state, the challenge and its method to the authorization server. That server saves the challenge alongside the code, client, redirect URI and expiry.
3. The client receives code and state through the browser. It checks state against the session and clears the pending transaction. Only the comparison is in this exercise.
4. The client sends the code, original redirect URI and verifier directly to the token endpoint. Here the client ID is already resolved and any required client authentication has passed. The server validates the record and claims it once.

## Edit task.go

- StateOK requires an exact nonempty match.
- S256 accepts 43–128 ASCII letters, digits or characters from `-._~`. Return an empty string otherwise. Hash the verifier text with SHA-256 and encode the digest as unpadded base64url. Compare against the two lines in fixtures/s256.txt.
- Redeem rejects a missing record, missing or unequal code, client or redirect, any method except S256, an empty or mismatched challenge, and any attempt at or after Expires. Both times are Unix seconds. An invalid attempt leaves the record available. A valid attempt changes its used flag exactly once even across goroutines.

Run `python3 check.py` here. Pass every check including exactly one winner out of 32. Explain how a database could enforce the same rule across multiple Go processes.

## Mastery check

1. Which party checks state and which checks the verifier?
2. Why would a second request still be a problem if its verifier is correct?
3. Retry — Two replicas read the same unused code. What must happen before either can proceed?

Read [RFC 6749 §4.1](https://www.rfc-editor.org/rfc/rfc6749#section-4.1), [RFC 7636 §4 and Appendix B](https://www.rfc-editor.org/rfc/rfc7636#section-4) and [RFC 9700 §2.1.1](https://www.rfc-editor.org/rfc/rfc9700#section-2.1.1).

_Updated: 2026-12-24_
