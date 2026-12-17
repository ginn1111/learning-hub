# 05 · Read live traffic

Can blue still have open sessions after its weight reaches zero? Build a small report to inspect that before stopping a release.

From this directory run `python3 check.py`. From the course root with Compose use `docker compose run --rm lab python3 05-observe/check.py`. The starter returns an empty report. Edit only `observe.py` and rerun.

## Read the two responses

The checker passes your function a callable named `cli`. Each call sends a text command to the running lab instance and returns its reply as a string. Uncomment the two print statements to inspect the replies.

- `show info` gives one process property per line. Find the exact `Version` key. Split each line at its first colon using `partition` and trim whitespace.
- `show stat` returns CSV. The header begins with a hash and a space. Remove that prefix before passing lines to Python's `csv.DictReader`. Read by column name so column order can change.

| Column | Meaning |
|---|---|
| pxname | Proxy name |
| svname | Server name or aggregate label such as BACKEND |
| status | Current state as reported, including any transition text |
| weight | Current weight used for selection |
| scur | Current sessions |
| stot | Cumulative sessions |

## Your task

Return a pair from `report(cli)`. The first item is the exact version string. The second is a dictionary with entries for blue and green in the api backend only. Each value is a tuple of the original status text, integer weight and integer current session count. Include both servers even if one has zero weight or no sessions. Read fresh data on each call.

For example, a single server entry could look like `"blue": ("UP", 75, 4)`. The values will vary. Pass when every reported field matches the live data.

## Mastery check

1. Which command tells you the HAProxy version, and which tells you how many sessions blue has now?
2. Blue has weight zero and three current sessions. What could happen if you stop it immediately?
3. Retry · Blue has scur 0 and stot 540. How many sessions are still open on blue?

References · [show info](https://www.haproxy.com/documentation/haproxy-runtime-api/reference/show-info/) and [show stat](https://www.haproxy.com/documentation/haproxy-runtime-api/reference/show-stat/).

_Updated: 2026-12-17_
