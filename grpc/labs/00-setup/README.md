# 00 · Run a real RPC locally

00 verifies the tools and loopback connection. 01 round-trips a job ID. 02 streams progress. 03 counts incoming bytes. 04 echoes messages while the client is sending. 05 stops work when a call ends. 06 traces request IDs. 07 gates calls with an interceptor. 08 decodes field errors. 09 verifies TLS and mTLS. 10 drains a server on SIGTERM.

| Tool | Tested version | Purpose |
|---|---|---|
| Go | 1.24.5 and 1.27.5 tested (module minimum 1.23) | Build the service |
| Python with venv | 3.12.16 and 3.12.3 tested (3.10–3.14 accepted) | Run client and checks |
| GNU Make | 4.4.1 and 4.3 tested | Automate setup |
| grpcio and grpcio-tools | 1.76.0 each | Client runtime and bundled compiler |
| grpcio-status and googleapis-common-protos | 1.76.0 and 1.72.0 tested | Decode structured status details in Lab 08 |
| protobuf | 6.33.5 | Python messages |
| protoc-gen-go and protoc-gen-go-grpc | 1.36.6 and 1.5.1 | Generate Go messages and service interfaces |
| grpc-go and Go protobuf | 1.71.0 and 1.36.6 | Serve calls and encode messages |

1. On macOS with Homebrew, run `brew install go python@3.12 make` if missing. On Linux install Go from https://go.dev/doc/install and Python 3.12 with venv and GNU Make from your package manager. On Debian and Ubuntu the venv module is a separate package: `sudo apt install python3.12-venv`. Without it, `make setup` stops with "ensurepip is not available". Install the package, delete the half-made `.venv` folder, and run `make setup` again. Verify `go version`, `python3.12 -V` and `make --version`. Use `gmake` if installed under that name.
2. From this folder run the following. Setup needs internet once. It installs requirements.txt in .venv, Go generators in .tools/bin and module dependencies via go.mod. Generated files come from proto/media.proto. No separate protoc installation is needed.

~~~sh
cd ../..
make setup PYTHON=python3.12
cd labs/00-setup
python3 check.py
~~~

3. Look for PASS Lab 00. The smoke test runs a reference pair so your own starter can still fail. Regenerate both languages with `make generate` from the root after a schema edit. Keep the plaintext service on loopback.

## Mastery check

1. Why generate code for both languages from one file?
2. What does the smoke test prove beyond checking tool versions?
3. Retry · After adding an RPC, which command refreshes the bindings?

The recorded outputs of this check (pass, starter state and a wrong dependency version) are in `../solutions/00-setup/verification.txt`. Open it only after your own run.

_Updated: 2026-12-17_
