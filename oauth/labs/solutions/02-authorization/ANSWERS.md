# 02 · Checkpoint answers

1. Sending a browser to an unverified destination lets an untrusted party control where the user lands. The authorization server must show its own error.
2. Browser query parameters are supplied by the caller. Use the authorization server's authenticated session and decision bound to this transaction.
3. Reject locally with 400 in this exercise. The URI must belong to the particular client that made the request.

_Updated: 2026-12-24_
