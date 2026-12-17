# 04 · Bidirectional streaming

**Objective:** After this lab you can return each reply without waiting for the client to finish sending.

**Purpose:** Chat, collaborative editing and live game state all use bidirectional streams. The two directions are independent, so a server that waits for the client to finish turns a conversation into a batch job. Source: Core Concepts (bidirectional streaming RPC) and Go/Python Basics in [SOURCES.md](../../SOURCES.md).

## Task

1. In `main.go`, make `Chat` send `"echo: "` plus the incoming text for every message.
2. Keep `Send` inside the `Recv` loop. Finish at `io.EOF`, and return other receive or send errors.
3. Run `python3 check.py`. The Python checker doesn't send message two until reply one arrives. A server that buffers until EOF stalls and fails.

The streams can move independently even though this simple handler alternates one receive with one send.

## Mastery check

1. Why would an upload-style implementation stall here?
2. Does gRPC itself pair messages one-for-one?
3. Retry · Can a server emit two replies for a single request?

_Updated: 2026-12-17_
