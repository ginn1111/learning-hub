# OAuth labs · Private Documents

A Go backend course on delegated access to private documents. Assume basic Go functions, structs, maps, HTTP requests and introductory SQL. No prior OAuth implementation required.

**Start** in [Lab 00](labs/00-setup/README.md). From this folder run `python3 labs/00-setup/check.py`. Then read Lab 01 before looking at its fixtures.

|Lab|After this you can|Source|Pass condition|
|---|---|---|---|
|[00-setup](labs/00-setup/README.md)|Verify your environment|Go httptest|Build three binaries and pass the HTTP smoke test|
|[01-fundamentals](labs/01-fundamentals/README.md)|Map the four roles|6749 §§1–2|Classify the actions and explain the password boundary|
|[02-authorization](labs/02-authorization/README.md)|Validate authorization requests|6749 §4.1.1, 9700 §2.1|Reject a near-match before login or consent|
|[03-pkce](labs/03-pkce/README.md)|Bind the callback and claim a code once|7636 §4 and Appendix B, 6749 §4.1|Observe exactly one concurrent winner|
|[04-access-tokens](labs/04-access-tokens/README.md)|Represent opaque tokens|6750 §5, 6749 §5|Reject expired or mismatched records and derive a lookup digest|
|[05-resource-api](labs/05-resource-api/README.md)|Protect Documents|6750 §§2–3|Distinguish missing credentials from insufficient scope|
|[06-refresh-rotation](labs/06-refresh-rotation/README.md)|Rotate a refresh family|9700 §4.14, 6749 §6|Detect replay and invalidate descendants under contention|
|[07-revocation-introspection](labs/07-revocation-introspection/README.md)|Revoke and inspect tokens|7009 §2, 7662 §2|Prove the same token becomes inactive|
|[08-client-credentials](labs/08-client-credentials/README.md)|Authorize service accounts|6749 §4.4|Prevent user impersonation and scope escalation|
|[09-oidc-optional](labs/09-oidc-optional/README.md)|Optional OIDC claims|OIDC Core §§2, 3.1.3.7|Reject an unrelated nonce or issuer after signature verification|
|[10-production-hardening](labs/10-production-hardening/README.md)|Harden service boundaries|9700 §§2, 4|Keep secrets out of logs and explain transport and rate decisions|

## How to work

1. Answer one concept question at a time. In Lab 01 draw your boundaries before opening the test data.
2. In each lab edit task.go and run `python3 check.py`. The starter compiles and intentionally fails. Tests copy only task.go plus that lab’s fixtures and tests into a temporary Go module. Keep helpers in task.go. Use `RACE=1 python3 check.py` for concurrency checks when a C compiler is available.
3. Earn one point each for protocol understanding, implementation or design, security, and tests with reasoning. Pass every automated check and score at least 3/4. If below the threshold, revisit the missed rule and answer the retry question. The checker cannot grade your explanation.
4. After the Lab 01 checkpoint, use [service assignments](INTEGRATION.md) to build the real endpoints incrementally. Keep demo secrets server-side. Skip Lab 09 if studying authorization only.
5. From the Learning Hub repository root, run `git switch -c learn/oauth main` once after the course merges. Work in `oauth/` and commit each passed lab with your notes on `learn/oauth`. See the [lab loop](../README.md#the-lab-loop).

The service baseline only serves / and /healthz. Exercises are isolated in a nested Go module so root tests never grade unfinished work. Solutions are kept under labs/solutions. For an explicit comparison, run `python3 check.py ../solutions/01-fundamentals` inside Lab 01 after your attempt. See [sources](SOURCES.md) and [verification](VERIFICATION.md).

## Advanced (not covered)

DPoP, mTLS token binding, PAR, JAR, federation, dynamic registration and full OIDC conformance. Implicit and password grants are excluded. Keep the stack local and use synthetic data.

_Updated: 2026-12-24_
