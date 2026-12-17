# 04 · Promote and roll back · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | weight-switch task and questions | no |
| `promote.txt` | your two `set weight` commands that move new traffic to green | yes |
| `rollback.txt` | your two `set weight` commands that move new traffic back to blue | yes |
| `haproxy.cfg` | config with health checks, blue at weight 100 and green at 0 | no |
| `check.py` | sends each command to the Runtime API and samples traffic after each switch | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
