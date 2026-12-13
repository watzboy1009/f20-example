#!/usr/bin/env python3
"""Copy a finished F20 Tools build into the installer payload.

    python3 stage-payload.py --version 1.0.1

Reads ../source/native/out/F20Tools and out/variants/<choice>/ (made by source/native/build.sh),
checks every file against out/F20Tools.sha256, and records the framework pair it was built against (hashes of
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
REQUIRED = ["F20Tools", "f20-restart-qnx", "F20Tools.manifest"]
PAGE = ["F20Tools.xml", "F20Tools_ALL_Images.zip"]
VARIANTS = ["restart", "hello", "restart+hello"]   # the installer's tick-box choices (v1.0.1)


def sha256(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--version", required=True, help="release version, e.g. 0.1")
    ap.add_argument("--out", type=Path, default=NATIVE / "out", help="build output folder")
    ap.add_argument("--frameworks", type=Path, default=NATIVE / "frameworks", help="the car's framework libraries")
    a = ap.parse_args()

    app_dir = a.out / "F20Tools"
    var_dir = a.out / "variants"
    sums_file = a.out / "F20Tools.sha256"
    if not app_dir.is_dir() or not sums_file.is_file():
        sys.exit(f"missing {app_dir} or {sums_file}: run source/native/build.sh first")
    if (app_dir / "f20-effects-qnx").exists():
        sys.exit("this build has screen effects; the installer does not offer them yet (build without --effects)")
    sums = {}
    for line in sums_file.read_text().splitlines():
        digest, name = line.split(None, 1)
        sums[name.strip().lstrip("*")] = digest
    names = sorted(p.name for p in app_dir.iterdir())
    if names != sorted(REQUIRED):
        sys.exit(f"out/F20Tools must hold exactly {REQUIRED}, found {names}")
    files = [f"F20Tools/{n}" for n in names]
    for v in VARIANTS:
        found = sorted(p.name for p in (var_dir / v).iterdir()) if (var_dir / v).is_dir() else []
        if found != sorted(PAGE):
            sys.exit(f"out/variants/{v} must hold exactly {PAGE}, found {found}")
        files += [f"variants/{v}/{n}" for n in PAGE]
    for rel in files:
        if sums.get(rel) != sha256(a.out / rel):
            sys.exit(f"{rel} does not match F20Tools.sha256")

    libs = {k: a.frameworks / f"lib{k.capitalize()}Framework.A.so" for k in ("app", "core")}
    for path in libs.values():
        if not path.is_file():
            sys.exit(f"missing {path}")

    payload = HERE / "payload"
    for sub in ("F20Tools", "variants"):
        if (payload / sub).exists():
            shutil.rmtree(payload / sub)
    for rel in files:
        (payload / rel).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(a.out / rel, payload / rel)
    info = {"version": a.version, "app": sha256(libs["app"]), "core": sha256(libs["core"]),
            "effects": False, "features": ["restart", "hello"]}
    (payload / "build.json").write_text(json.dumps(info, indent=2) + "\n")
    print(f"staged {len(files)} files for F20 Tools {a.version} into {payload}")
    print(f"framework pair: app {info['app'][:12]}..., core {info['core'][:12]}...")


if __name__ == "__main__":
    main()
