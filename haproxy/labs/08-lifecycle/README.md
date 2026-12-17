# 08 · Keep a promotion across a reload

After this lab you can distinguish a graceful reload from a restart and preserve runtime weights across either event. Allow 15 minutes. Use a private development machine or the course container because the checker briefly opens an admin listener on loopback.

## Experiment

From this folder run `python3 check.py`. From the course root the Compose equivalent is `docker compose run --rm lab python3 08-lifecycle/check.py`.

The checker starts two real HTTP servers, renders the placeholders, validates each configuration with `haproxy -c` and performs the following sequence.

| Event | Expected destination for four fresh requests |
|---|---|
| Cold start from the config | Blue |
| Runtime promotion | Green |
| Save server state and gracefully reload | Green |
| Stop, then start with the same state file | Green |
| Stop, delete the state file and start again | Blue |

A graceful reload here starts a replacement process with `-sf OLD_PID` so the old process can finish existing sessions. A restart stops the process first. Either way the new process reads the configuration. Runtime changes reside in memory. Graceful handoff alone does not save weights.

## Make it work

Edit only the two TODOs in haproxy.cfg. Keep both initial weights and all placeholders unchanged.

1. Use the manual's [server-state-file directive](https://docs.haproxy.org/3.0/configuration.html#3.1-server-state-file) to name a shared snapshot in the global section. Use the literal placeholder `@STATE@` as its path.
2. Use [load-server-state-from-file](https://docs.haproxy.org/3.0/configuration.html#4.2-load-server-state-from-file) to choose the shared source in defaults. The checker already writes the output of `show servers state` after promotion.
3. Rerun until all five checks pass. Missing-state notices are expected at the first and last starts. The old process can also log that its proxies stopped.

The snapshot is temporary. In a deployment, refresh it when state changes and store it where the replacement process can read it. A stale snapshot can restore an older rollout. See the [management guide on stopping and reloading](https://docs.haproxy.org/3.0/management.html).

## Mastery check

1. Which process finishes an in-flight session during a graceful reload?
2. If the checker omitted the snapshot export entirely, which server would receive new requests after reload?
3. Retry · You saved a green snapshot, then rolled back to blue in memory. What could happen on restart if the snapshot stays unchanged?

_Updated: 2026-12-17_
