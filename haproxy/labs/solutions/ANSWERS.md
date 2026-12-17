# Concept checks · Q1 / Q2 / Retry

- 00 · Browser → HTTP frontend. A show info response confirms admin access to a running HAProxy. Send GET / through the frontend and check its body.
- 01 · The frontend accepts the connection. A trailing slash preserves the path boundary and excludes /previewish. Bare /preview goes to stable.
- 02 · A backend defines a pool and policy, a server defines one destination. Only blue is registered in the starter. All four go to green.
- 03 · A listening socket can accept connections even if a dependency is down. A redirect can pass default HTTP checks while failing the readiness contract. One failure followed by success leaves the server UP and breaks the failure streak.
- 04 · Health and traffic allocation are separate. With no eligible server, fresh requests can receive 503. A fresh start restores blue from the config.

To check reference work from a lab, run e.g. `python3 check.py ../solutions/01-routing`. Setup takes no argument. Verification cases in verification.log use an inactive environment, missing binary, overly broad prefix, first-server policy, implicit redirect acceptance and reversed promotion order.

## Operations lab keys

- [05-observe](05-observe/ANSWERS.md)
- [06-drain](06-drain/ANSWERS.md)
- [07-tls](07-tls/ANSWERS.md)
- [08-lifecycle](08-lifecycle/ANSWERS.md)
- [09-deploy](09-deploy/ANSWERS.md)

The additional wrong cases use cumulative sessions, skip maintenance, omit origin verification, omit snapshot loading and stop a busy server.

_Updated: 2026-12-17_
