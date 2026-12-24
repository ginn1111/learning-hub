# gRPC fundamentals · Go server and Python client

**Prior knowledge:** Basic Go functions and error handling, Python functions and iterators, and how to run a command in a terminal. No prior Protobuf, HTTP/2, Docker, or database setup is required.

## Continue after Lab 05

From this directory on your learning branch, run `make setup` once to refresh Python dependencies. Then run `cd labs/06-metadata` and `python3 check.py`. Labs 06–10 reuse the MediaLab contract. Each focuses on one concern and runs independently. Lab 10 uses POSIX signals.

## Get ready

Requires **Go 1.23+**, **Python 3.10–3.14** with venv (3.12 recommended), and **Make**. Verified on Linux with Go 1.24.5 + Python 3.12.16 and with Go 1.27.5 + Python 3.12.3. On Debian and Ubuntu, install `python3.12-venv` first (see Lab 00). Setup installs the pinned generators and libraries; no standalone protoc is needed. Work on a `learn/grpc` branch, never on `main` (see [Usage](../README.md#usage)). Run these commands from this directory:

~~~sh
git switch -c learn/grpc main
~~~

Then:

~~~sh
go version
python3 --version
make setup
cd labs/00-setup
python3 check.py
cd ../01-unary
python3 check.py
~~~

Lab 00 should pass. The first Lab 01 check should **fail with a mismatch**, not a build error. Edit only your current lab's starter files. Each folder includes working implementations for earlier stages and starts its own Go server on a free loopback port. Once setup is done, you can check any individual folder without completing the others. Shared contract and tooling live in the topic root; check helpers live in labs/_shared/.

Run **python3 check.py** from inside the current lab. It builds your Go code, calls it from your Python code, and prints expected and actual outcomes with exit status 0 for a pass or nonzero for a fail. To compare with the reference after making your attempt, pass **../solutions/<lab-name>** to the same checker.

## TOC and mastery gates

| Module | After this you can… | Official sources (sections in SOURCES.md) | Move on when… |
|---|---|---|---|
| [0. Setup](labs/00-setup/README.md) | Generate both bindings and verify loopback. | Go and Python basics, code generation | The smoke test returns both IDs. |
| [1. Unary](labs/01-unary/README.md) | Trace the shared schema, channel, stub and handler. | Proto3 guide, Go/Python basics | Two different caller-supplied IDs come back unchanged. |
| [2. Server streaming](labs/02-server-stream/README.md) | Send progress updates and return a typed error. | Core Concepts, Go/Python basics, Status Codes | Five updates arrive in order and an empty ID returns INVALID_ARGUMENT. |
| [3. Client streaming](labs/03-client-stream/README.md) | Tell a client half-close apart from a failed receive. | Core Concepts and Go/Python basics | The reply gives the correct total bytes and chunks, including on an empty upload. |
| [4. Bidirectional streaming](labs/04-bidi/README.md) | Let requests and replies advance independently. | Core Concepts and Go/Python basics | The first echo arrives before the second message is sent. |
| [5. Deadlines and cancellation](labs/05-deadlines-cancellation/README.md) | Show that an ended call also stops server work. | Deadlines, Cancellation, Status Codes | Both client errors and prompt Go handler exit are observed. |
| [6. Metadata](labs/06-metadata/README.md) | Carry a request ID across a unary call. | H · Metadata | Two IDs stay separate, omission works and repeated keys follow the first-value rule. |
| [7. Unary interceptors](labs/07-interceptors/README.md) | Reject invalid metadata before dispatch. | I · Interceptors | Invalid credentials never reach the handler and valid calls preserve its result or error. |
| [8. Structured errors](labs/08-errors/README.md) | Read field violations in Python from a Go status. | J · Error handling | Invalid input carries a typed field violation and an absent job returns NOT_FOUND. |
| [9. TLS and mutual TLS](labs/09-tls-mtls/README.md) | Verify server identity and enforce trusted client certificates. | K · Authentication | TLS accepts the lab server and mTLS rejects missing and foreign client certificates. |
| [10. Graceful shutdown](labs/10-graceful-shutdown/README.md) | Drain active work after SIGTERM within a fixed budget. | L · Graceful shutdown | A short request completes and an overlong request is interrupted within the grace period plus tolerance. |

Don't move on until your checker passes and you pass the lab's **Mastery check**. The tutor asks the questions one at a time, and grades them against `labs/solutions/ANSWERS.md`. After a miss, the tutor explains the gap and asks the Retry question. Then write the lab's `NOTES.md` and commit it as `grpc NN-topic: pass`. If you get stuck, share the first FAIL line and what you tried. Each lab folder has a `COMPONENTS.md` that says which files to edit. Reference code and each lab's `verification.log` (checker runs against the solution, the starter and a classic mistake) live in `labs/solutions/`. Open them only after you finish.

**Advanced (not covered):** production identity providers, health and reflection, schema evolution, retry policies and load balancing.

_Updated: 2026-12-17_
