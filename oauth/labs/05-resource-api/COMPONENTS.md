# 05 · Components

- `fixtures/grants.json` contains synthetic lookup labels and grants at clock second 100. Real storage looks up safe token representations.
- `task.go` receives the lookup function and the clock. Inspect `r.Header.Values` for duplicates. Set response headers before calling `w.WriteHeader` or writing the body.
- `task_test.go` uses httptest to capture responses in memory. Add a case for a valid token with a differently capitalized scope.

The fixture models one document accessible to all approved readers. A multi-user service also checks document ownership or sharing policy.

_Updated: 2026-12-24_
