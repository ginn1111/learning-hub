# 09 · Components

- `Login` holds trusted client configuration, the nonce saved for this attempt, and a test clock.
- `VerifiedClaims` models the issuer (Iss), identifier within that issuer (Sub), intended recipients (Aud), optional authorized party (Azp), login binding (Nonce), issue time (Iat) and expiration (Exp). The fixture uses normalized Go fields. An absent Azp maps to an empty string.
- `task_test.go` mutates one claim at a time. Add a case for a missing token nonce while the session still has one.

## Integration boundary

For a live extension, configure a trusted issuer. Check the issuer in its [discovery metadata](https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderConfig) and obtain its public key set from the trusted HTTPS jwks_uri. Use a maintained verifier with an allowed signing algorithm before invoking this policy. The offline fixture simulates that step. Decoding JSON alone proves nothing about the sender.

_Updated: 2026-12-24_
