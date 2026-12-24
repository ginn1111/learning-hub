# 05 · Protect the Documents API

After this lab you can enforce access independently of the demo client. A bearer token gives its holder a way to use a grant. The API still needs to check its own audience and permissions on every request.

Read [RFC 6750 §§2.1, 3–3.1](https://www.rfc-editor.org/rfc/rfc6750#section-3.1). Implement `Documents` in `task.go` as a handler already routed to GET /documents. This lab fixes one exact challenge format to simplify tests.

| Condition | HTTP | WWW-Authenticate |
| --- | --- | --- |
| Multiple Authorization headers, access_token in query, missing Bearer value, or multiple credentials in one Bearer field | 400 | `Bearer error="invalid_request"` |
| No Authorization header or unsupported scheme | 401 | `Bearer` |
| Unknown, revoked, expired or wrong audience | 401 | `Bearer error="invalid_token"` |
| Valid grant without read scope | 403 | `Bearer error="insufficient_scope", scope="documents:read"` |
| Allowed | 200 | Omit |

Accept a case-insensitive Bearer scheme and one or more spaces before the token. Pass the opaque value to lookup. Require audience `documents`, expiry strictly after now, and a complete, case-sensitive `documents:read` entry in the space-separated scope string. Return `{"documents":["doc-42"]}` as application/json only on success.

Run `python3 check.py`. Pass all cases and explain the first two questions.

## Mastery check

1. Why can hiding the Read button never enforce this rule?
2. How does an expired token differ from a valid write-only grant in an HTTP response?

Retry — Give an example where a substring match would expose a document incorrectly.

_Updated: 2026-12-24_
