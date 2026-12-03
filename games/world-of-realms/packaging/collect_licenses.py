#!/usr/bin/env python3
"""배포 바이너리에 포함된 라이브러리의 원문 라이선스를 함께 묶는다."""
from pathlib import Path
import shutil
import subprocess
import sys

root = Path(__file__).resolve().parents[1]
out = Path(sys.argv[1])
out.mkdir(parents=True, exist_ok=True)
for source in sorted((root / "vendor").rglob("*")):
    if source.is_file() and source.name.upper().split(".")[0] in {
        "LICENSE", "LICENCE", "COPYING", "NOTICE", "PATENTS"
    }:
        target = out / source.relative_to(root / "vendor")
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)
goroot = Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
(out / "go").mkdir(exist_ok=True)
for name in ["LICENSE", "PATENTS"]:
    if (goroot / name).exists():
        shutil.copy2(goroot / name, out / "go" / name)
shutil.copy2(root / "assets/FONT-LICENSE-OFL.txt", out / "FONT-LICENSE-OFL.txt")
shutil.copy2(root / "vendor/modules.txt", out / "modules.txt")
shutil.copy2(root / "assets/voices/README.txt", out / "Thai-voice-provenance.txt")
