# 09 · TLS and mutual TLS

**Objective** — Verify server identity and enforce trusted client certificates.

## Exercise

In TLS the client verifies the server certificate against trusted roots and the target address. Mutual TLS adds client certificate verification at the server. The checker creates two temporary certificate authorities (CAs) using Go's standard library. The server certificate includes 127.0.0.1 as an IP subject alternative name. Each leaf has a role and its own private key. Keys stay in a temporary directory and are deleted after the check.

1. Run once. In TLS mode, the Python client must trust the lab CA and reject a server it cannot validate. Keep hostname verification enabled.
2. In Go's `config`, keep ordinary TLS unchanged. For `mtls`, use the supplied client CA pool and select the `tls.ClientAuthType` that requires a certificate and validates its chain. Merely checking that a certificate exists will accept the foreign client.
3. In Python's `connect`, pass the optional private key and certificate chain to the channel credentials along with the trusted roots. Both optional values are absent for ordinary TLS.
4. Rerun the checker. It also probes the server independently of your client. Rejected handshakes can print TLS diagnostics and produce UNAVAILABLE. A valid client must still succeed afterward.

The certificates are disposable fixtures. Certificate verification establishes an identity. Application permissions remain a separate decision.

## Check

Run `python3 check.py` in this folder. The starter should fail. TLS accepts the lab server and mTLS rejects missing and foreign client certificates. The checker runs a local Go process and Python calls for this lab only.

## Mastery check

1. Which peer verifies which certificate in mTLS?
2. Why test a foreign certificate as well as a missing one?
3. Retry · Why can a server certificate from the right CA still fail verification?

[Source K · Authentication](../../SOURCES.md) · [Files to edit](COMPONENTS.md)
