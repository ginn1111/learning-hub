# 05 · Deadlines and cancellation

**Objective:** After this lab you can show that when a call ends, the server work stops too.

**Purpose:** A client that gives up after 250 ms doesn't help if the server keeps burning CPU or holding a database connection for 2.5 s. Deadlines bound the caller's wait. Cancellation lets the server notice and stop, but only if the handler watches its context. Sources: Deadlines, Cancellation and Status Codes in [SOURCES.md](../../SOURCES.md).

## Task

1. In `main.go`, replace the blocking sleep in `wait` with a timer and a `select` over the timer and `ctx.Done()`. Stop the timer when you leave the function.
2. When cancellation wins, print `STOP` and the name as separate `fmt.Println` arguments, and return `status.FromContextError(ctx.Err()).Err()`. The checker watches for the `STOP` marker.
3. `GetJob` already passes its call context; `WatchJob` uses the stream's context. You only edit `wait`.
4. Run `python3 check.py`. It makes a short call that succeeds, gives a slow call a shorter deadline, and cancels `WatchJob` after its first update. It checks both client status codes and that Go stops both handlers promptly.

## Mastery check

1. Why does Python hit its deadline even if Go ignores cancellation?
2. How do the client's `CANCELLED` and `DEADLINE_EXCEEDED` cases differ?
3. Retry · Does a timeout prove that the database write didn't happen?

_Updated: 2026-12-17_
