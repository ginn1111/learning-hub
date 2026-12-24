# 02 · Decide what the authorization server shows

After this exercise you can validate a browser request before displaying login or consent. An untrusted redirect could send a future code to the wrong party. Compare the decoded callback string against the client's exact registration. A prefix, similar hostname or different path fails.

## Implement Stage in task.go

The tests simulate GET /authorize without a network listener. Return a short text label instead of rendering a page. Apply the first matching rule below. Never set Location or issue a code.

| Condition in order | Status | Body |
| --- | --- | --- |
| Method other than GET | 405 with Allow set to GET | method |
| Malformed query or failed request validation | 400 | invalid_request |
| No authenticated session | 200 | login |
| Logged in, decision empty | 200 | consent |
| Logged in, decision is allow | 200 | ready |
| Any other decision | 403 | denied |

Parse RawQuery once with url.ParseQuery. Require exactly one nonempty value each for client_id, redirect_uri, response_type and scope. Look up the client's registered URI in clients. This lab accepts only response type `code` and scope `documents:read`. Ignore extra fields. Only the trusted Session argument can establish identity or consent. It represents a server-side session already bound to this request.

Run `python3 check.py`. Pass every case and add a test for a missing field. These local status labels model the decision before rendering. Full OAuth error handling and the callback are separate steps.

## Mastery check

1. Why should an unknown redirect URI produce a local error?
2. Can a query parameter supply consent? Explain which component you trust.
3. Retry — A valid client sends another registered client's callback. What must happen before login?

Read [RFC 6749 §3.1.2.4 and §4.1.1](https://www.rfc-editor.org/rfc/rfc6749#section-3.1.2.4) and [RFC 9700 §2.1](https://www.rfc-editor.org/rfc/rfc9700#section-2.1).

_Updated: 2026-12-24_
