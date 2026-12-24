# Prepare an opaque token record · Components

- `task.go` defines the input and a single decision function. Add imports for crypto/sha256 encoding/hex as needed.
- `fixtures/cases.json` holds synthetic inputs and expected strings. Omitted fields take their Go zero values. Keep the supplied cases.
- `task_test.go` reads the table and compares each result. The checker runs a temporary copy with the selected task file.
- `check.py` accepts an optional candidate directory. Use `RACE=1 python3 check.py` with a supported Go race toolchain.

After passing, follow the corresponding service exercise in [Integration](../../INTEGRATION.md).

_Updated: 2026-12-24_
