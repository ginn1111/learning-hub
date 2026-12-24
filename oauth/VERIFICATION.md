# Verification · Go 1.24.5 on Linux

Python 3.12.16 ran each checker with RACE=1. A zero exit means success. Each wrong implementation compiled and failed a behavioral assertion. The last column identifies the mistake injected during verification.

|Lab|Reference exit|Starter exit|Wrong exit|Injected mistake|
|---|---|---|---|---|
|01|0|1|1|Delegated validation to client|
|02|0|1|1|Accepted redirect prefix|
|03|0|1|1|Allowed replay|
|04|0|1|1|Accepted expiry boundary|
|05|0|1|1|Matched scope substring|
|06|0|1|1|Kept replayed family active|
|07|0|1|1|Ignored revocation|
|08|0|1|1|Accepted public client|
|09|0|1|1|Ignored nonce|
|10|0|1|1|Allowed plaintext with only one safeguard|

The three binaries built and served / and /healthz with HTTP 200 on loopback. Root go test -race ./... and go vet ./... passed with the live suite skipped. LAB_STEP=7 correctly rejected the unfinished service routes. Setup rejected a missing Go executable and a simulated Go 1.20 with installation guidance. Compose YAML parsed. Docker, Go 1.27.4, PostgreSQL, SQL migration and end-to-end OAuth were not exercised.

## Selected output from reference tests

```text
task_test.go:95: concurrent winners: expected 1, got 1
task_test.go:59: replay committed expected true, got true
task_test.go:60: winner cannot refresh again expected 0, got 0
```

_Updated: 2026-12-24_
