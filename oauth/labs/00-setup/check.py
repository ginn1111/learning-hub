from pathlib import Path
import subprocess, sys, re, os
root=Path(__file__).resolve().parents[2]
print("Python",sys.version.split()[0],flush=True)
if sys.version_info < (3,9):
    sys.exit("Install Python 3.9+ and use python3.")
def run(*args):
    try:
        return subprocess.check_output(args,cwd=root,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,GOWORK="off",GOTOOLCHAIN="local")).strip()
    except (OSError,subprocess.CalledProcessError) as e:
        sys.exit(str(getattr(e,"output",e))+"\nInstall Go 1.24+, put its bin first on PATH and check the baseline files.")
v=run("go","version")
print(v,flush=True)
match=re.search(r'go(\d+)\.(\d+)',v)
if not match or tuple(map(int,match.groups()))<(1,24):
    sys.exit("Install Go 1.24+ and put its bin first on PATH.")
print(run("go","build","-buildvcs=false","./cmd/...") or "PASS three binaries")
print(run("go","test","-count=1","-v","./internal/platform"))
