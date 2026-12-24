# 07 · Answer key

1. An unauthorized caller receives 401. An authorized API gets 200 with active false for an expired token, without a reason.
2. Repeating the operation preserves its effect and avoids revealing whether a token existed.
3. Cached approval can outlive revocation and allow requests during the remaining cache interval.

_Updated: 2026-12-24_
