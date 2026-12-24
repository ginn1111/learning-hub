# 09 · OpenID Connect (optional)

After the core OAuth labs, decide whether an already verified ID token belongs to this login. With the `openid` scope the client requests identity information. An ID token describes an authentication event for the client. The Documents API still expects an access token.

## Exercise

Read [OIDC Core §§2 and 3.1.3.7](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation) and inspect `fixtures/login.json`. Implement `Accept` in `task.go` using the following deliberately narrow client policy.

- Require a nonempty subject and an exact match to a nonempty expected issuer.
- Accept exactly one audience, the nonempty client ID. When an authorized party is present it must equal that ID.
- This client always sends a fresh nonce. Reject a missing or different nonce.
- Use UTC Unix seconds with zero clock tolerance. Require a positive issue time no later than the supplied clock. Reject at or after expiry.

Run `python3 check.py`. Pass all cases and explain the first two questions before moving on. For the later integration, consume the saved login attempt once, even though this function only checks claims.

## Mastery check

1. A signed ID token lists the Documents API as its only audience. Should the demo client use it for login? Why?
2. Two login attempts use the same provider and client. What ties a returned ID token to the correct attempt?

Retry — How could two different providers both issue subject u42 without referring to the same user?

_Updated: 2026-12-24_
