# 09 · TLS and mutual TLS

Edit **main.go and client.py**. Look for TODO comments.

| File | Role |
|---|---|
| `main.go` | Go server on a temporary loopback port |
| `client.py` | Python functions imported by the checker |
| `check.py` | Entry point for this lab |
| `../_shared/operations.py` | Builds the server, loads the client and checks outcomes |
| `../../proto/media.proto` | Existing MediaLab contract, unchanged |
| `../_shared/certs.go` | Issues disposable certificates for both TLS modes |

After passing, write your own `NOTES.md` on the learning branch.
