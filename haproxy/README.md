# HAProxy • From one endpoint to a safe rollout

Assumes basic shell commands, HTTP paths and status codes. Labs 05 and 09 include small Python functions. Allow 45 minutes for the foundations and 75–100 minutes for the operations labs.

## Continue from Lab 04

Work on your `learn/haproxy` branch, never on `main`. See [Usage](../README.md#usage) for the branch model and the lab loop. Bring in the new labs, run Lab 00 to check your setup, then start Lab 05.

~~~sh
git fetch origin
git switch learn/haproxy || git switch -c learn/haproxy origin/main
git merge origin/main
cd haproxy
docker compose build
docker compose run --rm lab
docker compose run --rm lab python3 05-observe/check.py
~~~

Edit labs/05-observe/observe.py on your host. Rerun the last command after each edit. An empty report is the expected first failure. The project mounts the current directory read-only in the container. You only need to rebuild for image changes.

Native users and new learners can start with [Lab 00](labs/00-setup/README.md). Run python3 check.py inside each exercise directory. Each exercise starts independently. This checkout retains completed work for Labs 00–04. The starters for Labs 05–09 should fail until you finish each exercise. When the check passes, have the tutor interview you on the lab's Mastery check, one question at a time. After a miss, the tutor explains the gap and asks the Retry question. Then write the lab's `NOTES.md` and commit it as `haproxy NN-topic: pass`. Keys, examples and per-lab test logs are in labs/solutions/. Open them only after you finish.

## Course map

| Lab | After this you can | Source in SOURCES.md | Pass when |
|---|---|---|---|
| [00 Setup](labs/00-setup/README.md) | Separate HTTP traffic from admin commands | A · stats socket, bind | HTTP and Runtime API respond |
| [01 Routing](labs/01-routing/README.md) | Select a backend with a path ACL | A · path_beg, use_backend | All five paths reach the right release |
| [02 Balance](labs/02-balance/README.md) | Share traffic across servers | B · balance, server | Eight requests alternate evenly |
| [03 Health](labs/03-health/README.md) | Remove and restore an unready server | C · HTTP checks | Both failure and recovery cycles pass |
| [04 Switch](labs/04-switch/README.md) | Promote green and roll back to blue | D · status and weight, E · set weight | Both directions keep an eligible server |
| [05 Observe](labs/05-observe/README.md) | Read process and session metrics | F · show info, D · show stat | Report version, status, weight and live sessions across three snapshots |
| [06 Drain](labs/06-drain/README.md) | Take a busy server through maintenance | G · set server state | A held request finishes while green serves new traffic, then blue returns |
| [07 TLS](labs/07-tls/README.md) | Configure termination, passthrough and verified re-encryption | H · TLS, A · bind and verifyhost | Certificate identities and origin transports match on all three paths |
| [08 Lifecycle](labs/08-lifecycle/README.md) | Preserve a promotion through reload and restart | I · reload, J · snapshots, A · state file | Five routing tests demonstrate when state survives |
| [09 Deploy](labs/09-deploy/README.md) | Automate rollout and rollback decisions | C–G · checks, statistics, weights and states | Handle failed readiness, failed smoke test, drain timeout and success |

## What runs locally

Each checker starts temporary loopback services and real HAProxy processes. The checker fills @...@ placeholders, validates the configuration and cleans up when done. Run on a private development machine. Lab 08 and the fallback for restricted Unix sockets use temporary loopback admin ports accessible to local users. Lab 07 creates disposable certificates. Lab 09 records a simulated container stop and makes real traffic changes only to the lab proxy.

This revision also fixes the Lab 03 mock server by sending an empty readiness response. Existing exercise files from 00–04 keep their original tasks.

## Advanced (not covered)

Sticky sessions, mutual TLS, DNS discovery, distributed deployment locking, long-lived WebSocket migration, rate limits and performance tuning.

_Updated: 2026-12-17_
