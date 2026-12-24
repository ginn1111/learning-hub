# From exercises to services

Start after the roles and basic flow checkpoint. These are implementation assignments. Only the baseline and isolated test harnesses ship here. Never use actual accounts or production credentials.

## Wiring

Keep the common router for / and /healthz. Add a dedicated mux per binary, mount the common handler as its fallback and pass the composed handler to the HTTP server. Keep the baseline test scoped to the common router. Write new tests against each composed mux. Use html/template and no browser-side tokens.

After Lab 01, start the database as described in Lab 00. Apply the starter schema once to the isolated lab database.

```sh
docker compose exec -T db psql -v ON_ERROR_STOP=1 -U lab -d oauth < migrations/001_sandbox.sql
docker compose exec -T db psql -U lab -d oauth -c '\dt study.*'
```

Expect seven tables. Use schema-qualified table names. Add pgx/v5 when implementing persistence, review the chosen version and commit go.mod and go.sum. Copy go.sum into the build stage once dependencies exist. Configure a restricted database account separately. The initial schema leaves credentials and sessions to the learner. Use localhost for host processes and Docker service names for internal connections. Browser callback URLs must stay browser-reachable.

## Milestones

|Lab|Build|Evidence before merge|
|---|---|---|
|01|Draw browser, client, issuer, Documents and storage. Mark every credential crossing a boundary.|Describe one forbidden transfer and one denied API call.|
|02|Create GET /authorize, server-side login and consent forms with transaction-bound CSRF protection and session renewal. Register demo as a public PKCE client for this exercise.|Valid requests show login. Invalid callbacks stay local. A forged consent fails. No redeemable code yet.|
|03|Add Connect, callback and POST /token. Save fresh state and verifier per attempt. Require S256, short expiry and exact bindings. Use a shared transaction and a stub grant result until Lab 04.|Race two independent DB connections against one code. Exactly one succeeds. Rollback after a simulated storage failure leaves no partial issuance.|
|04|Generate 32 random bytes with crypto/rand for opaque tokens. Return a short-lived bearer response over the server channel with no-store and no-cache. Store digests and grant metadata.|Inspect rows for plaintext leakage. Test the exact expiry second and a revoked grant.|
|05|Implement GET /documents on 8081 and Call API on 8082. Keep credentials in the Go client session. Scope access to the correct owner and audience.|Test 200, 401 and 403. A second user cannot see the first user's document.|
|06|Implement refresh_token with a family transaction. Retain spent digests and serialize changes across processes. Reject scope expansion.|Race two refreshes, confirm a single winner and committed family invalidation on reuse. Confirm another family remains valid.|
|07|Implement authenticated POST /revoke and /introspect. Check caller permissions independently.|Inspect active status before and after revocation. Verify the API rejects a revoked token.|
|08|Add a confidential worker with service-only permissions and client_credentials.|No interactive consent, user identity or refresh token. Reject unauthorized clients.|
|09|Optional after 08. Add issuer discovery, JWKS, signed ID tokens and a maintained verification library. Bind login to nonce.|Reject wrong key, issuer, audience, nonce and expired tokens. Never use an ID token as the API credential.|
|10|Review TLS, trusted proxy settings, rate limits, log redaction, key rotation, session cookie flags and error metrics.|Run denied requests, check all logs for synthetic secrets and record a rollback plan. No production compliance is implied.|

## Live checks

Once your local implementation runs, use `LAB_STEP=2 go test -count=1 -v ./tests` in `oauth/`. Raise the step to 3, 5 and 7 as you progress. These tests assume the public demo registration in the migration and a local 400 response for invalid callbacks. They send synthetic requests to loopback only. The untouched scaffold should fail them. Add your own successful browser flow and database integration tests for the evidence above.

_Updated: 2026-12-24_
