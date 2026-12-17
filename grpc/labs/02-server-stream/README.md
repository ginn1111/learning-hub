# 02 · Server streaming and status

**Objective:** Send several responses to one request and return meaningful gRPC status for invalid input.

In main.go, implement WatchJob. An empty job ID must produce INVALID_ARGUMENT before any progress is sent. For any non-empty ID, send 0, 25, 50, 75 and 100 in order. Use the stream's Send method for each response, return any Send error, and return nil when finished. The Python caller gets an iterator; it may get an RPC error while iterating rather than when it creates the iterator.

Run **python3 check.py**. All earlier checks still run. The new checks expect the exact progress sequence and INVALID_ARGUMENT.

Before the key: How many requests does WatchJob receive per call? Does receiving a progress message prove the whole call succeeded?

Retry question — Where might an exception occur in synchronous Python: before creating the iterator, or in the loop?
