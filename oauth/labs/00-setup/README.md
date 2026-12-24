# 00 · Run the baseline

The [course table](../../README.md) lists every objective. Three local HTTP services share a small HTML template. A health check establishes HTTP liveness only.

|Tool|Version|Use|
|---|---|---|
|Go|1.24 minimum, 1.24.5 tested|Build, HTTP, crypto, concurrency and testing|
|Python|3.9 minimum, 3.12.16 tested|Standard-library checker|
|C compiler|Optional for normal checks, GCC tested|Go race detector on Linux|
|Docker Compose|v2 optional, untested|Run the local stack|
|Go and PostgreSQL images|1.27.4 and 17.12 per plan, untested|Container build and database|

## Install and verify

1. Check `go version` and `python3 --version`. Install missing tools via [Go](https://go.dev/doc/install) and [Python](https://www.python.org/downloads/). On macOS with Homebrew use `brew install go python`. On Linux, if go prints “Unknown option”, check `type -a go` and put the Go compiler first in PATH.
2. No packages to install. The root and lab go.mod files isolate the Go modules. Python uses only its standard library. If desired, create a virtual environment at the `oauth/` folder with `python3 -m venv .venv`. In fish activate with `source .venv/bin/activate.fish`.
3. From the `oauth/` folder run the following.

```sh
cd labs/00-setup
python3 check.py
cd ../01-fundamentals
cat README.md
```

The check builds all three commands and makes real HTTP requests on temporary loopback ports. For the actual UI run `go run ./cmd/auth-server`, `go run ./cmd/resource-server` and `go run ./cmd/demo-client` from `oauth/` in separate terminals. Open localhost on ports 8080, 8081 and 8082. Stop with Ctrl+C before using Docker.

## Optional local infrastructure

Install [Docker Compose](https://docs.docker.com/compose/install/) and check `docker compose version`. From `oauth/` generate a local password once if no .env exists.

```sh
python3 -c 'import secrets; open(".env","x").write("LAB_DB_PASSWORD="+secrets.token_hex(24)+"\n")'
docker compose up -d --build
docker compose ps
docker compose exec db pg_isready -U lab -d oauth
docker compose down
```

The database persists in a named volume. Keep .env private. If a host port is busy stop the conflicting local lab first. Go services have no database dependency until you implement storage.

## Mastery check

1. What does /healthz actually verify?
2. Why are protocol routes absent?
3. Retry — Can the setup checker pass with PostgreSQL stopped?

_Updated: 2026-12-24_
