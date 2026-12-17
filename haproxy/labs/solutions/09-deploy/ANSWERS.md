# 09 · Answer key

1. Readiness checks a limited endpoint. A real client request through the frontend can reveal a routing error or application regression even when readiness returns 200.
2. The viewer may still have a live session on blue. Stopping blue can interrupt the stream. Leave blue running at zero weight and check again later.
3. The restored routing policy must select healthy green and exclude stopped blue. Runtime changes alone can disappear on restart.

_Updated: 2026-12-17_
