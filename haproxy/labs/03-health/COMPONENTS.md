# 03 · A listening app can be unready · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | readiness-check task and questions | no |
| `haproxy.cfg` | your config: add `GET /ready` health check accepting only 200 in backend api | yes |
| `check.py` | cycles green's `/ready` through 503, 200, 302, 200 and checks status and traffic | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
