# 07 · TLS

1. Passthrough leaves the HTTP path encrypted until the app decrypts the TLS records.
2. Re-encryption. The browser verifies the edge. HAProxy separately verifies the app certificate and hostname.
3. No. A peer can negotiate encryption using an unrelated identity. Check its trust chain and expected name.

The wrong example in verification.log replaced the re-encryption server verification options with verify none. The bytes were encrypted and all three HTTP probes succeeded, but the explicit verification check failed.

_Updated: 2026-12-17_
