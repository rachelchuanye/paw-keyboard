"""Build the portable Windows releases from any host with Go and Python 3."""
from pathlib import Path
import hashlib
import os
import subprocess
import tempfile
import zipfile

root = Path(__file__).resolve().parents[1]
out = root / "dist" / "stage1"
out.mkdir(parents=True, exist_ok=True)
for goarch, label in (("amd64", "x64"), ("arm64", "arm64")):
    env = dict(os.environ, GOOS="windows", GOARCH=goarch, CGO_ENABLED="0")
    with tempfile.TemporaryDirectory() as folder:
        exe = Path(folder) / "PawKeyboard.exe"
        subprocess.run(["go", "build", "-trimpath", "-ldflags=-s -w -H=windowsgui",
                        "-o", str(exe), "./src"], env=env, cwd=root, check=True)
        target = out / f"PawKeyboard-0.1.0-win-{label}.zip"
        with zipfile.ZipFile(target, "w", zipfile.ZIP_DEFLATED) as z:
            z.write(exe, exe.name)
            z.write(root / "使用说明.txt", "使用说明.txt")
        with zipfile.ZipFile(target) as z:
            assert z.testzip() is None
            assert z.read(exe.name) == exe.read_bytes()
        print(label, hashlib.sha256(target.read_bytes()).hexdigest(), flush=True)
