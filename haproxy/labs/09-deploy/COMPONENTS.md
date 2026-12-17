# 09 · Automate a blue/green rollout · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | `deploy(ops)` task, scenarios and mastery check | no |
| `deploy.py` | your `deploy(ops)` function returning abort, rollback, timeout or success | yes |
| `haproxy.cfg` | config with health checks, blue at weight 100 and green at 0 | no |
| `check.py` | runs your function through four scenarios and checks weights, traffic and stops | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `../_shared/practice.py` | shared grading for labs 05, 06 and 09 (live stats, held request, deploy scenarios) | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
