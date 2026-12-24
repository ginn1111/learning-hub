# 06 · Answer key

1. A spent ID links a replay to its family. Deleting that link could leave an active descendant usable.
2. The first request rotates successfully. The retry presents the spent predecessor and revokes the family, so the client must obtain fresh authorization.
3. Each process has its own mutex. Both can act on the same database state unless storage enforces the transition atomically.

_Updated: 2026-12-24_
