# Local HTTP contract

- `fixtures/tokens.json` contains invented labels for four tokens. The test hashes them before storage. Now is fixed at 100 seconds.
- `task_test.go` uses httptest to send requests without opening sockets. Its Basic authentication fixture is only a test double.
- `task.go` contains a map of record values. Reading a value gives a copy. Write the changed copy back under the lock. Use `json.NewEncoder(w).Encode` to write an object after setting Content-Type.

After the checkpoint, link this decision to the Documents API. Verify the API still enforces scope and denies a previously accepted token immediately after revocation. The offline test models access tokens only.

_Updated: 2026-12-24_
