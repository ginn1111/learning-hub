# 00 · Run the first request · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | install steps, Compose alternative and the three questions | no |
| `check.py` | checks Python, HAProxy and OpenSSL versions, then one request and `show info` | no |
| `haproxy.cfg` | ready-made config: frontend web, admin socket, blue and green backends | no |
| `../_shared/run.py` | shared runner: starts blue/green test servers and a private HAProxy, then grades the lab | no |
| `../../compose.yaml`, `../../Dockerfile` | optional container that runs the checks with pinned versions | no |
| `NOTES.md` | your notes after you pass, committed on your learn/haproxy branch only | yes, create it |

_Updated: 2026-12-17_
