# 07 · Where does TLS end?

Predict which certificate a browser will see, then configure three HTTPS paths. A TLS connection encrypts a hop between two endpoints. The client checks a certificate against a trusted issuer or certificate and the requested name. Here both identities are named localhost, with different keys. The edge is HAProxy. The origin is the app.

## Start

Use HAProxy 3.0+ with +OPENSSL in `haproxy -vv`, Python 3.10+ with ssl and the OpenSSL 3.x command line. On Debian use `sudo apt-get install openssl`. On macOS install `brew install openssl@3` and ensure `openssl version` reports OpenSSL 3.x. For Fish run `fish_add_path (brew --prefix openssl@3)/bin`.

From here run `python3 check.py`, or from the course root run `docker compose run --rm lab python3 07-tls/check.py`. The starter serves plain HTTP on all three ports. An HTTPS probe may report WRONG_VERSION_NUMBER because the first bytes it sees are HTTP. Each run creates fresh one-day certificates and private keys in a temporary directory and removes them afterward. No system trust store changes are needed.

## Edit haproxy.cfg

A listen section combines a frontend and backend for one service. Keep the section names, @TERM@, @PASS@, @RE@, and the server name app. Choose @HTTP@ or @HTTPS@ as the destination port. Keep each server directive on one line. Start with one section at a time.

| Listener | Browser sees | Origin receives | Goal |
|---|---|---|---|
| terminate | edge certificate | Plain HTTP | Decrypt at HAProxy and inspect requests |
| passthrough | origin certificate | TLS | Forward the original TLS session intact |
| reencrypt | edge certificate | TLS | Inspect HTTP at HAProxy and start a second, verified TLS session |

- Use mode http when HAProxy processes HTTP and mode tcp for raw bytes.
- On bind, the option ssl enables TLS termination and crt selects a certificate and private key bundle. The temporary edge bundle is edge.pem.
- On server, ssl starts a new TLS session. In passthrough the bytes already contain the client's TLS handshake.
- On the reencrypt server line, explicitly require certificate validation with verify required. Use ca-file to trust origin.crt for this local experiment and verifyhost to check localhost. The checker inspects those three settings as well as testing the network path.

Rerun until all three probes and the verification setting pass. Each output pair reports the certificate identity followed by the transport observed by the origin.

## Mastery check

1. Which listener prevents HAProxy from routing by HTTP path? Why?
2. Which listener uses two independent TLS handshakes? Who verifies the origin?
3. Retry · Can encrypted traffic alone prove you reached the intended origin?

[HAProxy TLS basics](https://www.haproxy.com/documentation/haproxy-configuration-tutorials/security/ssl-tls/basics-enable-tls/) · [Configuration manual, listen, bind, verifyhost](https://docs.haproxy.org/3.0/configuration.html)

_Updated: 2026-12-17_
