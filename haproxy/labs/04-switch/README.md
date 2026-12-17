# 04 · Promote and roll back

Run `python3 check.py`. Blue begins at weight 100 and green at 0. Both versions are running. The checker sends the lines in promote.txt, then rollback.txt, to the same running HAProxy process.

The Runtime API accepts `set weight BACKEND/SERVER VALUE`. Use api as the backend and 0 or 100 as the absolute weight. Use one command per line. In this pool zero excludes a server from ordinary new traffic. Existing connections can continue. A weight change does not edit the config file.

Write two commands in each file. Finish promotion with green alone serving new requests. Finish rollback with blue alone. After every command at least one UP server must have positive weight. A short overlap is allowed. The checker reads show stat CSV by column name and samples six fresh requests after each switch. Both servers are healthy in this exercise. In a real rollout confirm target readiness first.

## Mastery check

1. Why inspect both status and weight?
2. What happens if both weights become zero between commands?
3. Retry · Which release gets traffic after a fresh start from the unchanged config?

_Updated: 2026-12-17_
