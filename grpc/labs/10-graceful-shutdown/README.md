# 10 · Graceful shutdown

**Objective** — Drain active work after SIGTERM within a fixed budget.

## Exercise

During a deployment, the old server should stop accepting new calls while giving existing calls time to finish. Lab 05 bounded a single RPC. This lab bounds the lifetime of the whole server during shutdown. Use Linux or macOS for the SIGTERM exercise.

1. Read `main`. It serves in a goroutine, waits for a signal and calls `drain` before exiting. The checker signals only the child server after it logs ACTIVE.
2. In `drain`, start the blocking graceful operation in the existing goroutine. Close the done channel only when draining finishes. Keep the main goroutine free to select between completion and timeout.
3. Set the timer from the supplied budget. On timeout keep the immediate stop fallback. Preserve the DRAINED and FORCED log markers.
4. Run both scenarios using the checker. A 700 ms request must finish during the 1.5 s grace period. A 10 s request must be interrupted. In both cases the listener must close promptly. The checker starts a fresh process for each scenario.

This exercise uses a plaintext loopback server to isolate shutdown timing. Earlier exercises remain independently runnable.

## Check

Run `python3 check.py` in this folder. The starter should fail. A short request completes and an overlong request is interrupted within the grace period plus tolerance. The checker runs a local Go process and Python calls for this lab only.

## Mastery check

1. Why must main stay alive after Serve returns?
2. Why have an immediate stop fallback?
3. Retry · What fails if the blocking graceful call runs before the timeout select?

[Source L · Graceful shutdown](../../SOURCES.md) · [Files to edit](COMPONENTS.md)
