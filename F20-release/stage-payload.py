#!/usr/bin/env python3
"""Copy a finished F20 Tools build into the installer payload.

    python3 stage-payload.py --version 0.1

Reads ../source/native/out/F20Tools (made by source/native/build.sh), checks every file against
out/F20Tools.sha256, and records the framework pair it was built against (hashes of
../source/native/frameworks/*.so) in payload/build.json. The installer refuses a car whose
framework hashes differ. Nothing here talks to a car.
"""
import argparse
import hashlib
import json
import shutil
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
NATIVE = HERE.parent / "source" / "native"
REQUIRED = ["F20Tools", "f20-restart-qnx", "F20Tools.manifest", "F20Tools.xml", "F20Tools_ALL_Images.zip"]
OPTIONAL = ["f20-effects-qnx"]


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--version", required=True, help="release version, e.g. 0.1")
    ap.add_argument("--out", type=Path, default=NATIVE / "out", help="build output folder")
    ap.add_argument("--frameworks", type=Path, default=NATIVE / "frameworks", help="the car's framework libraries")
    a = ap.parse_args()

    app_dir = a.out / "F20Tools"
    sums_file = a.out / "F20Tools.sha256"
    if not app_dir.is_dir() or not sums_file.is_file():
        sys.exit(f"missing {app_dir} or {sums_file}: run source/native/build.sh first")
    sums = {}
    for line in sums_file.read_text().splitlines():
        digest, name = line.split(None, 1)
        sums[Path(name.strip().lstrip("*")).name] = digest
    names = sorted(p.name for p in app_dir.iterdir())
    for name in REQUIRED:
        if name not in names:
            sys.exit(f"build is missing {name}")
    for name in names:
        if name not in REQUIRED + OPTIONAL:
            sys.exit(f"unexpected file in build: {name}")
        if sums.get(name) != sha256(app_dir / name):
            sys.exit(f"{name} does not match F20Tools.sha256")

    libs = {k: a.frameworks / f"lib{k.capitalize()}Framework.A.so" for k in ("app", "core")}
    for path in libs.values():
        if not path.is_file():
            sys.exit(f"missing {path}")

    payload = HERE / "payload"
    target = payload / "F20Tools"
    if target.exists():
        shutil.rmtree(target)
    target.mkdir(parents=True)
    for name in names:
        shutil.copy2(app_dir / name, target / name)
    info = {"version": a.version, "app": sha256(libs["app"]), "core": sha256(libs["core"]),
            "effects": "f20-effects-qnx" in names}
    (payload / "build.json").write_text(json.dumps(info, indent=2) + "\n")
    print(f"staged {len(names)} files for F20 Tools {a.version} into {target}")
    print(f"framework pair: app {info['app'][:12]}..., core {info['core'][:12]}...")


if __name__ == "__main__":
    main()
