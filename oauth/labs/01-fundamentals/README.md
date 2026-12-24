# 01 · Trace a delegated read

A person wants a third-party Go app to read private documents once. The app runs on 8082, the authorization service on 8080 and Documents on 8081. A scope names a permission. A code is a short-lived intermediate credential. A bearer token accompanies an API request. OAuth concerns delegated access. OIDC adds identity information.

**First, without opening the fixtures**, draw the browser and three servers. Describe who approves, who requests the data, who issues the token and who validates it. Why keep the password away from the app? Explain one case the API should deny.

Then classify each Action as owner, client, authorization-server or resource-server. Return forbidden for unsafe or unknown actions. A confidential client can protect credentials on its backend. A public client cannot rely on a shared secret embedded in distributed code.

## Check your work

Edit `Decide` in `task.go`. Run `python3 check.py` here. Every fixture must pass. Explain one denial or mistake the checker catches and add a new case in `fixtures/cases.json`.

## Mastery check

1. Which role controls the password prompt and why?
2. Can the demo app present a code at /documents?
3. Retry — Can a bundled JavaScript secret prove client identity?

Read RFC 6749 §§1.1–1.3, 2.1 in the [source guide](../../SOURCES.md) after your first attempt.

_Updated: 2026-12-24_
