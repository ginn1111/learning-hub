# 01 · Unary · Components

| File | What it is | Edit it? |
|---|---|---|
| `README.md` | the task and the mastery-check questions | no |
| `client.py` | Python client; `get_job` sends a hard-coded ID | yes |
| `main.go` | Go server; `GetJob` returns a hard-coded ID | yes |
| `check.py` | builds this folder's `main.go`, starts it on a free loopback port, calls it through `client.py` and compares results | no |
| `../_shared/check_common.py` | the checker logic every lab shares; each lab runs the checks for its stage and all earlier ones | no |
| `../../proto/media.proto` | the service contract both languages are generated from | no |
| `../../generated/`, `../../gen/` | Python and Go bindings made by `make generate`; don't edit, regenerate | no |
| `NOTES.md` | your notes after you pass, committed on your `learn/grpc` branch only | yes, create it |

_Updated: 2026-12-17_
