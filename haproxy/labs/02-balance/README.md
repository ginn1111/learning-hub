# 02 · Share the work

Run `python3 check.py`. In haproxy.cfg, the frontend now selects one pool named api. Each active server line registers a destination. Lines beginning with # are comments. The line format is `server NAME HOST:PORT`. Round robin rotates among eligible servers according to their weights.

Enable both releases with equal weight. Keep roundrobin. Rerun the check and inspect eight sequential requests, each on a new connection.

## Mastery check

1. How does a backend differ from a server?
2. Why can round robin still send every request to blue?
3. Retry · If only green remains eligible, where do the next four requests go?

_Updated: 2026-12-17_
