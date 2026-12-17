from pathlib import Path
import re
import subprocess as sp
import sys

root = Path(__file__).resolve().parents[2]
py = root / ".venv/bin/python"
if len(sys.argv) != 1:
    sys.exit("Run python3 check.py without arguments.")
if not py.exists():
    sys.exit("FAIL missing .venv. Run make setup from the project root.")
def verify(cmd, expected, fix):
    try:
        value = sp.check_output(cmd, cwd=root, text=True, stderr=sp.STDOUT).strip().splitlines()[0]
    except (OSError, sp.CalledProcessError, IndexError) as err:
        sys.exit(f"FAIL {cmd[0]} {err}. {fix}")
    ok = re.search(expected, value)
    print("PASS" if ok else "FAIL", *cmd, "=>", value, flush=True)
    if not ok:
        sys.exit(f"Expected {expected}. {fix}")

setup = "Run make setup from the project root."
verify(["go","version"], r"go1\.(?:2[3-9]|[3-9]\d)\.", "Install Go 1.23 or newer.")
verify(["make","--version"], "GNU Make", "Install GNU Make.")
verify([".venv/bin/python","-V"], r"Python 3\.1[0-4]\.", "Create .venv with Python 3.12 and rerun make setup.")
for line in (root/"requirements.txt").read_text().splitlines():
    name, pin = line.split("==")
    verify([".venv/bin/python","-c",f"from importlib.metadata import version; print(version('{name}'))"], "^"+re.escape(pin)+"$", setup)
for name, pin in [("protoc-gen-go","1.36.6"),("protoc-gen-go-grpc","1.5.1")]:
    verify([".tools/bin/"+name,"--version"], re.escape(pin)+"$", setup)
for name,pin in [("grpc","1.71.0"),("protobuf","1.36.6")]:
    verify(["go","list","-m","google.golang.org/"+name], " v"+re.escape(pin)+"$", "Restore go.mod and run go mod download.")
print("Smoke test using the reference server and client", flush=True)
if sp.call([py,"labs/01-unary/check.py","labs/solutions/01-unary"], cwd=root):
    sys.exit("FAIL smoke test. Check local loopback access and rerun make setup.")
print("PASS Lab 00")
