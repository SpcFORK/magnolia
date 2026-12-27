#!/usr/bin/env python3
"""Regenerate the standalone web installer's UI DrawList from Oak libraries."""
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
OUTPUT = ROOT / "installer/bootstrap/installer-ui.json"


def main():
    with tempfile.TemporaryDirectory() as directory:
        exe = Path(directory) / ("magnolia.exe" if os.name == "nt" else "magnolia")
        subprocess.run(["go", "build", "-o", str(exe), "."], cwd=ROOT, check=True)
        result = subprocess.check_output(
            [str(exe), "--no-hints", "tools/installer/bootstrap-ui.oak"], cwd=ROOT
        )
    data = json.loads(result)
    OUTPUT.write_text(json.dumps(data, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    print(f"Wrote {OUTPUT.relative_to(ROOT)}")


if __name__ == "__main__":
    main()
