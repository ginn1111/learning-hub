# 06 · Drain a server before maintenance · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | drain/maint/ready task and questions | no |
| `commands.txt` | your three `set server api/blue state ...` commands, sent at different points | yes |
| `haproxy.cfg` | config with health checks, blue and green at equal weight | no |
| `check.py` | holds a request on blue, applies your commands and checks traffic and state | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `../_shared/practice.py` | shared grading for labs 05, 06 and 09 (live stats, held request, deploy scenarios) | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
