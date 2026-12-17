# HAProxy • One endpoint, two releases

Assumes basic shell commands and HTTP paths and status codes. Allow about 45 minutes. Start with labs/00-setup/README.md.

| Lab | After this you can | Source in SOURCES.md | Pass when |
|---|---|---|---|
| 00 Setup | Separate HTTP traffic from admin commands | A · stats socket, bind | GET / returns blue and show info responds |
| 01 Routing | Select a backend with a path ACL | A · path_beg, use_backend | All five paths reach the right release |
| 02 Balance | Share requests across servers | B · balance, server | Eight requests alternate evenly |
| 03 Health | Remove and restore an unready server | C · HTTP checks | Both failure and recovery cycles pass |
| 04 Switch | Promote green and roll back to blue | D · status and weight, E · set weight | Both directions pass with an eligible server after each command |

Each lab starts with its own working baseline. Run the check first, change the indicated files and rerun. Explain the two questions before moving on. After a miss, revisit the relevant directive and try the retry question. Reference files and the verification log are under labs/solutions/.

Every run creates two local Python HTTP servers, substitutes temporary ports and a socket path for the @...@ placeholders, validates the rendered config with haproxy -c, then launches HAProxy in the foreground. The checker stops the process when it finishes. Leave the placeholders intact.

## Advanced (not covered)

TLS termination, sticky sessions, connection draining for long streams, reload persistence, DNS discovery, rate limits and performance tuning.
