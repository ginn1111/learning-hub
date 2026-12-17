# 03 · Client streaming

**Objective:** After this lab you can aggregate a Python iterator of binary chunks into a single Go reply, and tell a client half-close apart from a failed receive.

**Purpose:** File uploads and batched metric writes stream from the client and get one summary back. The server must know when the client finished sending normally, and when the stream broke. Sources: Core Concepts (client streaming RPC, RPC life cycle) and Go/Python Basics in [SOURCES.md](../../SOURCES.md).

## Task

1. In `main.go`, finish `Upload`. Call `Recv` repeatedly, add the length of each chunk's bytes, and increment the chunk count.
2. When `Recv` returns `io.EOF`, the client has closed its sending side. Send one summary with `SendAndClose`. Return any other receive error.
3. Run `python3 check.py`. The fixture sends arbitrary binary bytes: three chunks totalling six bytes, and an empty stream that must return two zeros. The server doesn't need to store the chunks.

## Mastery check

1. What does `io.EOF` mean here?
2. Why can the server count the data without buffering the upload?
3. Retry · Should a connection error be treated like EOF and return a summary?

_Updated: 2026-12-17_
