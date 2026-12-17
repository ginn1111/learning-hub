# 08 · Answers

1. The retiring process finishes existing sessions while the replacement handles new ones.
2. With no state file and the supplied initial weights, blue receives traffic.
3. HAProxy could reload the stale green weights. Refresh the snapshot after rollback.

Run `python3 check.py ../solutions/08-lifecycle` in the starter folder. The second case in verification.log declared the shared path but omitted the load directive. It lost the promotion on reload and restart.

_Updated: 2026-12-17_
