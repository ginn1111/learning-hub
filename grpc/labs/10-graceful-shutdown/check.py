from pathlib import Path
import sys

here = Path(__file__).resolve().parent
sys.path.insert(0, str(here.parent / "_shared"))
from operations import run

if __name__ == "__main__":
    raise SystemExit(run(10, here))
