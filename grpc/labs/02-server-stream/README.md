# 02 · Server streaming and status

**Objective:** After this lab you can send several responses to one request and return a meaningful gRPC status for invalid input.

**Purpose:** Progress bars, log tails and search results that arrive in pages all use server streaming. A typed status code such as `INVALID_ARGUMENT` lets a caller tell "you sent bad input" apart from "the server broke". Sources: Core Concepts (server streaming RPC), Go/Python Basics, Status Codes in [SOURCES.md](../../SOURCES.md).

## Task

1. In `main.go`, implement `WatchJob`. An empty job ID must return `INVALID_ARGUMENT` *before* any progress is sent.
2. For any non-empty ID, send 0, 25, 50, 75 and 100 in order with the stream's `Send` method. Return any `Send` error, and return `nil` when finished.
3. Run `python3 check.py`. All earlier checks still run. The new checks expect the exact progress sequence and `INVALID_ARGUMENT`.

The Python caller gets an iterator. It may get an RPC error while iterating, not when it creates the iterator.

## Mastery check

1. How many requests does `WatchJob` receive per call?
2. Does receiving a progress message prove the whole call succeeded?
3. Retry · In synchronous Python, where can the exception occur: when the iterator is created, or in the loop?

_Updated: 2026-12-17_
