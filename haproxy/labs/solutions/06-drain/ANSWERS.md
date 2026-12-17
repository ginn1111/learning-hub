# 06 · Answer key

1. The held request started before draining. HAProxy keeps that session on blue until it finishes or closes.
2. Use drain. Health probes continue. Maintenance pauses them. Ready restores eligibility once health and weight allow it.
3. Check the application's job tracker. Let the export finish or hand it off safely before stopping the worker. HAProxy counts proxy sessions and cannot tell you whether a background job is complete.

_Updated: 2026-12-17_
