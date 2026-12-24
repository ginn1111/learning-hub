# 07 · Revocation and introspection

**Goal** — Let a client stop access and let the API ask whether a token is still usable. Work in memory after the refresh lab.

Revocation changes stored state. Introspection reads the state on behalf of a permitted API. The caller's credentials and the token being queried have different jobs. Read [RFC 7009 §2](https://www.rfc-editor.org/rfc/rfc7009#section-2) and [RFC 7662 §2](https://www.rfc-editor.org/rfc/rfc7662#section-2).

## Task

Complete `Service.ServeHTTP` in `task.go`. These rules define the lab's limited HTTP profile.

1. Recognize `/revoke` and `/introspect`. Allow POST only (405 for other methods). Call `s.Authenticate(r)`. Only demo may revoke and only docs may introspect. Return 401 for any other caller.
2. Call `r.ParseForm()`. Require exactly one nonempty token in `r.PostForm["token"]` (400 on error). A URL query alone cannot supply the token.
3. Hash the token bytes with `sha256.Sum256`. Protect map access with the mutex from Lab 06.
4. Revocation marks an owned record revoked. For this exercise, return empty 200 even for repeated, unknown or foreign tokens. Leave foreign records untouched.
5. Introspection returns 200 with application/json and just `{"active":true}` or `{"active":false}`. Active requires a known, unrevoked token for the calling API whose expiry is strictly later than Now.

Run `python3 check.py`. Pass when the same token changes from active to inactive after revocation, and all negative cases pass.

## Mastery check

1. How does an unauthorized caller differ from a permitted caller checking an expired token?
2. Why return the same response when revoking twice?
3. Retry question — What could go wrong if the API caches an active result for ten minutes?

_Updated: 2026-12-24_
