# 05 · Answers

1. A caller can send HTTP directly, so the resource server must enforce the grant.
2. An expired token fails validation with 401 invalid_token. A valid write-only grant lacks read permission and receives 403 insufficient_scope.
3. documents:reader contains documents:read as a substring. Only a complete scope entry authorizes access.

_Updated: 2026-12-24_
