# 03 · A listening app can be unready

Run `python3 check.py`. The servers still accept TCP connections when /ready fails. Normal requests keep returning a color, so an incorrect health policy is visible.

Edit backend api in haproxy.cfg. Keep check on each server. inter sets the interval, fall counts consecutive failures before removal and rise counts consecutive successes before recovery. Add a probe using `option httpchk METHOD PATH` and a success rule using `http-check expect status CODE`. Without a strict expectation, HTTP checks normally accept 2xx and 3xx.

Use GET /ready and accept only 200. Rerun. Green cycles through 503, 200, 302 and 200. Watch both status and traffic.

## Mastery check

1. Why can a TCP check miss a broken dependency?
2. Why test a redirect as well as a 503?
3. Retry · With fall 2, what happens after one failed check followed by a success on an UP server?

_Updated: 2026-12-17_
