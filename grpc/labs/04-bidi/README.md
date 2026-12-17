# 04 · Bidirectional streaming

**Objective:** Return each reply without waiting for the client to finish sending.

In main.go, make Chat send "echo: " plus the incoming text for every message. Finish at io.EOF and propagate other receive or send errors. Keep Send inside the Recv loop. The streams can progress independently even though this simple handler alternates one receive with one send.

Run **python3 check.py**. The Python checker won't send message two until reply one arrives. A server that buffers until EOF fails instead of demonstrating independent directions.

Before the key: Why would an upload-style implementation stall here? Are messages necessarily paired one-for-one by gRPC itself?

Retry question — Could a server emit two replies for a single request?
