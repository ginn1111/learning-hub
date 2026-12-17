# 05 · Read live traffic · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | `show info` / `show stat` task and mastery check | no |
| `observe.py` | your `report(cli)` function returning version and blue/green status, weight, scur | yes |
| `haproxy.cfg` | config with health checks, blue at weight 100 and green at 0 | no |
| `check.py` | compares your report with live stats before, during and after a held request | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `../_shared/practice.py` | shared grading for labs 05, 06 and 09 (live stats, held request, deploy scenarios) | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
