# 04 · Prepare an opaque token record

An opaque credential carries no claims for the caller to interpret. Assume a trusted issuer supplied the sample Raw value and the grant metadata. In this user grant exercise reject an empty raw token or subject, audience other than documents, inactive grant, revoked record or Now at or after Expires (Unix seconds). Return deny on rejection. Otherwise return the lowercase hexadecimal SHA-256 lookup key for the exact raw bytes. Go Sum256 returns an array. Slice it with [:] to encode it.

This digest supports lookup. It cannot make a predictable token safe. For the integration task use crypto/rand and store the grant, audience, approved scopes and expiry alongside the digest.

## Check your work

Edit `Decide` in `task.go`. Run `python3 check.py` here. Every fixture must pass. Explain one denial or mistake the checker catches and add a new case in `fixtures/cases.json`.

## Mastery check

1. Why generate a random credential before hashing?
2. Where does audience come from?
3. Retry — What goes wrong if expiry uses only >?

Read RFC 6749 §§5.1, 10.3 and RFC 6750 §5 in the [source guide](../../SOURCES.md) after your first attempt.

_Updated: 2026-12-24_
