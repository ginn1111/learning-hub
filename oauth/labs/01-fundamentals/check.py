"""Run just this exercise, always with the original tests and fixtures."""
from pathlib import Path
import os, shutil, subprocess, sys, tempfile
lab = Path(__file__).resolve().parent
source = Path(sys.argv[1] if len(sys.argv)>1 else lab)/"task.go"
if not source.is_file():
    sys.exit(f"Expected {source}. Pass a folder containing task.go.")
with tempfile.TemporaryDirectory() as tmp:
    dest = Path(tmp)
    shutil.copy(source,dest)
    shutil.copy(lab/"task_test.go",dest)
    shutil.copytree(lab/"fixtures",dest/"fixtures")
    shutil.copy(lab.parents[1]/"go.mod",dest)
    cmd = ["go","test","-count=1","-v"]
    if os.getenv("RACE")=="1":
        cmd.append("-race")
    result = subprocess.run(cmd+["."],cwd=tmp,env=dict(os.environ,GOWORK="off",GOTOOLCHAIN="local"))
    sys.exit(result.returncode)
