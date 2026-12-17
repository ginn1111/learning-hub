# 06 · Drain a server before maintenance

Blue is serving a long HTTP request. Your goal is to take it out of rotation, let that request finish, and return blue to service after maintenance. Both servers start healthy with equal weight. This pool has no session persistence.

## Try it

Run `python3 check.py` here or `docker compose run --rm lab python3 06-drain/check.py` from the course root. Expect the starter to fail because it keeps blue available throughout the exercise.

Edit only `commands.txt`. Use exactly three lines in the form `set server BACKEND/SERVER state STATE`. Target `api/blue` on every line. The checker sends each line to HAProxy at a different point in the exercise.

| State | Eligible for ordinary new requests | Active health checks |
|---|---|---|
| ready | Yes, when healthy with positive weight | Continue |
| maint | No | Pause |
| drain | No | Continue |

1. While blue is busy, send new requests to green alone. Keep checking blue's health. The checker lets the held request finish and waits for blue's current session count (`scur`) to reach zero.
2. During simulated maintenance, keep blue out of rotation and pause its health checks.
3. After maintenance, restore health checks and let both healthy servers receive new requests.

Rerun the check. Pass when the held request finishes on blue, green serves new requests during the interruption, and both servers serve traffic after recovery.

## From the lab to a deployment

The checker keeps both processes alive. During a real deployment, allow time for active sessions to finish before you stop the old process. Check application work that HAProxy cannot see, such as background jobs. Set a drain deadline. For long-lived WebSockets, plan a graceful close and client reconnection if the deadline expires. The application also needs time to finish its own shutdown after it receives a stop signal.

## Mastery check

1. Why might blue have a positive `scur` even when all new requests reach green?
2. Which state lets you keep observing blue's readiness while it is out of rotation?
3. Retry · If blue has zero sessions but an export is still running in the background, what else should the deployment check?

[HAProxy Runtime API · Change a server’s state](https://www.haproxy.com/documentation/haproxy-runtime-api/reference/set-server/)

_Updated: 2026-12-17_
