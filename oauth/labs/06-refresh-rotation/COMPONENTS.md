# Rotation components

- `fixtures/family.json` seeds one family with a synthetic lookup ID and a fixed expiry in Unix seconds.
- `task.go` models one family in memory. A Go map returns false for a missing boolean key. Allocate the map before writing.
- `task_test.go` starts two goroutines with a shared signal and collects both results before checking the family. Either caller can win.

## PostgreSQL follow-up

After the checkpoint, move this invariant into a transaction. Keep a unique lookup digest for each refresh token and a shared family row. Lock that row before reading token status, then persist the spend and successor together. Persist a replay revocation even when returning an OAuth error. Test with two database connections and verify the final family state from a third. The offline check covers the memory model only.

_Updated: 2026-12-24_
