from pathlib import Path
import sys
here = Path(__file__).resolve()
sys.path.insert(0, str(here.parent.parent / "_shared"))
from check_common import main
if __name__ == "__main__":
    raise SystemExit(main(3, here.parent))
