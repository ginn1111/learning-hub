# 01 · Preview routing

Run `python3 check.py` here. The starter sends every request to stable. Edit haproxy.cfg in frontend web.

An ACL names a condition. For example, `acl docs path_beg /docs/` tests the start of the path. A rule like `use_backend manuals if docs` selects a backend by name. Place conditional rules above the default. The default handles unmatched requests.

Send paths beginning with /preview/ to candidate. Keep /previewish and all other paths on stable. Keep both existing server addresses. Rerun the check.

## Mastery check

1. Which section receives the connection?
2. Why is the slash after preview important?
3. Retry · Predict the destination for /preview without a trailing slash.

_Updated: 2026-12-17_
