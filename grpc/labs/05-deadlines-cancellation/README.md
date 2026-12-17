# 05 · Deadlines and cancellation

**Objective:** Observe the difference between the Python call ending and the Go work stopping.

In main.go, replace the blocking sleep in wait with a timer and a select over the timer and ctx.Done(). Stop the timer when leaving the function. When cancellation wins, print STOP and the name as separate fmt.Println arguments (the checker observes this marker) and return status.FromContextError(ctx.Err()).Err(). GetJob already passes its call context; WatchJob uses the stream's context.

Run **python3 check.py**. The checker makes a successful short call, gives a slow call a shorter deadline, and cancels WatchJob after its first update. It verifies both client status codes and that Go stops both handlers. The log markers serve only as local proof of work stopping.

Before the key: Why does Python hit its deadline even if Go ignores cancellation? What is different about the client's CANCELLED and DEADLINE_EXCEEDED cases?

Retry question — Does a timeout prove that the database write didn't happen?
