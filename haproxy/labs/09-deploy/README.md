# 09 · Automate a blue/green rollout

Turn a manual release into a Python function that can safely stop, roll back or finish. Blue is healthy and serves all new traffic. Green is already running at weight 0. Imagine a viewer is still watching a stream on blue.

Run `python3 check.py` in this folder, or `docker compose run --rm lab python3 09-deploy/check.py` from the course root. Edit only `deploy.py` and rerun until all four scenarios pass. The checker supplies a fresh environment. You do not need a completed Lab 08.

## Operations available inside deploy(ops)

| Call | Effect |
|---|---|
| `ops.ready("green")` | Returns True when green passes the readiness check. |
| `ops.weight(color, value)` | Changes the runtime weight for "blue" or "green". Use 0 or 100. |
| `ops.smoke()` | Tests a client request after promotion. A ready release can still fail this test. |
| `ops.wait_empty("blue")` | Waits up to the lab deadline for active sessions to reach zero. Returns True on success. |
| `ops.stop("blue")` | Records a simulated service stop. No Docker service is stopped. |

Use `if not` to take a failure branch and `return` to finish that branch. Keep at least one healthy server at positive weight after **each** change. Blue stays available for rollback until the smoke test passes.

| Scenario | Required outcome | Return string |
|---|---|---|
| Green fails readiness | Leave weights untouched. | `"abort"` |
| Smoke test fails after switching to green | Restore blue as the sole destination for new requests. | `"rollback"` |
| Smoke test passes but a blue session outlasts the deadline | Leave green serving new requests and blue running at zero weight. | `"timeout"` |
| Smoke test passes and blue drains | Stop blue once, after confirming it is empty. | `"success"` |

A timeout needs follow-up. In a real rollout, alert an operator or schedule a recheck. Before retiring blue, persist the verified target in the deployment configuration or a tested state restoration mechanism. This exercise changes runtime weights only. A fresh start using the old configuration could route traffic back to a stopped server.

## Mastery check

1. Why run a smoke test after green has passed readiness?
2. What could happen to a viewer if the script treats a drain timeout as success?
3. Retry · If HAProxy restarts after blue has stopped, what must be true of its startup configuration?

_Updated: 2026-12-17_
