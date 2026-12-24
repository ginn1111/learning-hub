# 02 · Components

| Piece | Purpose |
| --- | --- |
| task.go | Stage receives a response writer, request, client registry and trusted transaction session. |
| fixtures/clients.json | Two independent registrations, one fixed callback each. |
| task_test.go | httptest.NewRequest creates an in-memory request. NewRecorder captures status, headers and body. |
| check.py | Tests the candidate task.go with the supplied registry. |
| net/url | ParseQuery returns a map of string slices and a possible error. Get alone hides repeated values. |
| net/http | WriteHeader sets a status before the first body write. Writing a body alone defaults to 200. |

_Updated: 2026-12-24_
