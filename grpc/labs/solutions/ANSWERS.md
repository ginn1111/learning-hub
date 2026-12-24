# gRPC · Answer key

Grade each answer against the key below. A learner's answer passes if it names the idea in **bold**, in their own words. Each lab's `verification.log`, next to its reference code, holds the checker runs against the solution, the starter and a classic mistake.

## 00 · Setup

1. One `.proto` file is the single contract. **Both bindings are generated from the same service and message definitions**, so the two languages can't drift apart on field names or numbers.
2. **A live call over loopback proves that routing, encoding and decoding work together.** Version checks only prove that the tools exist.
3. Retry · **`make generate`** from the topic root. It regenerates both the Go and the Python bindings.

## 01 · Unary

1. **Both calls return `demo`**, the constant Python still sends. Go faithfully echoes whatever arrives, so the check still fails.
2. **The `.proto` service and message declarations.** Generation produces the Python stub and the Go server interface from it. The generated bindings route the call; `main.go` implements it.
3. Retry · **No.** The contract is fine. **First check whether the channel can reach a running server** (the address, and whether the process is up).

## 02 · Server streaming

1. **One request.** The server then sends zero or more responses.
2. **No.** A message proves only that part of the stream arrived. **The call can still end with an error status** after it.
3. Retry · **In the loop.** A remote failure surfaces while you iterate, not when the iterator is created.

## 03 · Client streaming

1. **The client closed its sending side normally** (half-close). The upload is complete, so it's time to send the summary.
2. **Each chunk's length can be added to a running total before the chunk is discarded.** Nothing needs to be kept in memory.
3. Retry · **No.** Return the error. Treating a broken stream like EOF would **report an incomplete upload as successful**.

## 04 · Bidirectional streaming

1. The client waits for reply one before it sends message two. **A server that waits for EOF never sends reply one**, so both sides wait until the deadline.
2. **No.** gRPC keeps order within each direction but **doesn't pair requests with replies**. One-for-one pairing is this app's rule.
3. Retry · **Yes**, if the application protocol allows it. The directions are independent.

## 05 · Deadlines and cancellation

1. **The client enforces its own deadline** and gives up on its side. Stopping the server's work needs **the handler to cooperate with its context**.
2. **`CANCELLED` means user code ended the call explicitly** (`call.cancel()`). **`DEADLINE_EXCEEDED` means the time budget ran out.**
3. Retry · **No.** Side effects may already have happened. **Cancellation is not rollback.**

## 06 · Metadata

1. A request ID tracks one RPC. A job ID identifies the resource across calls.
2. Skip setting that header and still return the job. Guard the slice before indexing.
3. Retry · Only the first value, by this service's explicit convention.

## 07 · Unary interceptors

1. The policy requires one unambiguous value. Rejecting before dispatch avoids performing protected work.
2. Authentication succeeded, but the request may still fail business validation.
3. Retry · No. A streaming RPC requires a stream interceptor or another applicable control.

## 08 · Structured errors

1. An empty ID needs correction. A valid identifier can refer to a missing resource.
2. Typed fields give the client a stable contract even if the wording changes.
3. Retry · Keep the code and return an empty list of violations.

## 09 · TLS and mutual TLS

1. The client checks the server chain and target identity. The server checks the client chain and client usage.
2. A presence-only policy rejects a missing certificate but can accept an untrusted issuer.
3. Retry · The target may be missing from its SANs, or the certificate may be expired or unsuitable for server authentication.

## 10 · Graceful shutdown

1. Serve can return when the listener closes while existing calls are still draining. Exiting main would interrupt them.
2. An active stream might never finish. A bounded shutdown prevents deployment from hanging indefinitely.
3. Retry · The timer cannot trigger the fallback while the caller remains blocked. Run the drain concurrently.

_Updated: 2026-12-17_
