# 00 · Run the first request

00 checks the environment. 01 routes preview requests. 02 shares traffic. 03 simulates failed readiness. 04 switches releases and rolls back. 05 reads metrics. 06 drains active sessions. 07 tests three TLS paths. 08 restores runtime weights. 09 automates a rollout.

| Dependency | Version | Purpose |
|---|---|---|
| Python | 3.10+ course minimum, 3.12.16 tested | HTTP fixtures and checks, standard library only |
| HAProxy | 3.0+ course minimum, 3.0.11-1+deb13u5 tested | Proxy and Runtime API |
| OpenSSL CLI | 3.x required for 07, 3.5.10 tested | Generate disposable certificates with a TLS-enabled HAProxy build |
| Docker Engine and Compose | Optional alternative, target Engine 24+ and Compose v2, untested | Isolated Linux runner |
| socat | Optional 1.7+, untested | Manual Unix socket inspection |

## Native setup

1. Install the tools. On macOS run `brew install python@3.12 haproxy openssl@3`. On Debian 13 run `sudo apt-get update` then `sudo apt-get install python3 python3-venv haproxy openssl`. Check that haproxy is on PATH. On Debian you may need `export PATH="/usr/sbin:$PATH"` or `fish_add_path /usr/sbin`. The checks start a private process and leave system services alone.
   Check `openssl version` for OpenSSL 3.x. In Fish on macOS, use `fish_add_path (brew --prefix openssl@3)/bin`. In Bash or Zsh use `export PATH="$(brew --prefix openssl@3)/bin:$PATH"`.
2. From the haproxy course root run `python3 -m venv --without-pip .venv` (use python3.12 if needed). No pip packages are required. The Dockerfile records the exact runtime pins for the optional container.
3. In Fish run `source .venv/bin/activate.fish`. In Bash or Zsh run `source .venv/bin/activate`.
4. Run `cd labs/00-setup` then `python3 check.py`. Expect PASS for HTTP, Runtime API and Lab 00. Reactivate in each new shell.

## Compose alternative

With Docker Desktop or Colima and the Compose plugin running, execute from the course root. This uses a single disposable container with all three processes. Edit on the host.

~~~sh
docker compose build
docker compose run --rm lab
docker compose run --rm lab python3 01-routing/check.py
~~~

Replace 01-routing with each subsequent directory, e.g. 05-observe or 09-deploy. If Debian has retired the pinned package, use native setup or update the Dockerfile pin to the available 3.0 patch.

## What runs

The frontend listens for client requests. The backend lists destinations. The admin socket accepts text commands such as `show info`. This is a separate interface. Use a private development machine. The check prefers a permission-restricted Unix socket and falls back to a temporary loopback admin port if Unix socket creation is denied. Other local users could access that port.

Optional native experiment with socat installed via brew or apt. Run `env LIVE=1 python3 -u check.py`. In a second terminal use curl with the printed URL. For a Unix socket, substitute the printed path in `echo 'show info' | socat stdio UNIX-CONNECT:/path/to/admin.sock`. Stop with Ctrl+C. Live mode skips grading.

## Mastery check

1. Which interface should a browser use?
2. What does a successful show info prove?
3. Retry · If the admin socket is inaccessible, what separate test checks the data path?

_Updated: 2026-12-17_
