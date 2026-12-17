# Concept checks

0. The same service and message definitions drive both bindings. A live call proves that routing, encoding and decoding work together. Retry — run `make generate` at the root.


1. **Unary.** With Go fixed but the Python client still hard-coded, both calls return demo. The .proto service and message declarations drive generation for both languages; the generated bindings route the call, while main.go implements it. **Spare:** If the Python stub is generated correctly but the server isn't running, is changing the proto the right first step? **Key:** No, check whether the channel can reach a running server.
2. **Server stream.** One request; the server sends zero or more responses. A message proves only that part of the stream arrived; the call can still end in error. **Spare:** Where might an exception occur in synchronous Python: before creating the iterator, or in the loop? **Key:** A remote failure can surface during iteration.
3. **Client stream.** EOF indicates the client closed its sending side normally. Each chunk has a byte length that can be added before discarding that chunk. **Spare:** Should a connection error be treated like EOF and return a summary? **Key:** No, propagate the error instead of reporting an incomplete upload as successful.
4. **Bidi.** The client waits for reply one before advancing; a server waiting for EOF cannot send that first reply. gRPC preserves order within each direction but does not pair requests and replies one-for-one; pairing is our app's rule. **Spare:** Could a server emit two replies for a single request? **Key:** Yes, if the application protocol allows it.
5. **Deadlines.** The client enforces its own budget, while the handler must cooperate with the context to stop work. CANCELLED here is explicit user-code action; DEADLINE_EXCEEDED means the budget expired. **Spare:** Does a timeout prove that the database write didn't happen? **Key:** No, side effects may have already happened; cancellation is not rollback.

