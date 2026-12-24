# Source guide

Context7 supplied RFC 6749 extracts on registered callbacks. Web retrieval checked the RFC Editor texts, OpenID specifications, Go HTTP test documentation and PostgreSQL locking guidance. Section numbers are in the course table. The Notion plan supplies the architecture, sequence, scoring and Docker targets.

- [RFC 6749](https://www.rfc-editor.org/rfc/rfc6749) defines roles, grants, client types and endpoint errors.
- [RFC 6750](https://www.rfc-editor.org/rfc/rfc6750) covers Bearer challenges, scope and transport.
- [RFC 7636](https://www.rfc-editor.org/rfc/rfc7636) specifies S256 and provides the public test vector.
- [RFC 9700](https://www.rfc-editor.org/rfc/rfc9700) updates older guidance on redirects, PKCE and rotation.
- [RFC 7009](https://www.rfc-editor.org/rfc/rfc7009) covers revocation. [RFC 7662](https://www.rfc-editor.org/rfc/rfc7662) defines active status and authenticated introspection.
- [OIDC Core](https://openid.net/specs/openid-connect-core-1_0.html#IDTokenValidation) covers ID token checks. [Discovery §4](https://openid.net/specs/openid-connect-discovery-1_0.html#ProviderConfig) describes provider configuration.
- [Go httptest](https://pkg.go.dev/net/http/httptest) covers recorders and test servers. [PostgreSQL §13.3](https://www.postgresql.org/docs/17/explicit-locking.html) covers row locks for shared state.

The exercises use a deliberately narrow local policy. Fixed fixture identities, simulated clocks and simplified errors are teaching choices.

_Updated: 2026-12-24_
