#!/usr/bin/env python3
"""Watch Go CLI source files and rebuild the local binary on change."""

from __future__ import annotations

import hashlib
import os
import subprocess
import sys
import time
from pathlib import Path

WATCH_DIRS = [Path("cmd"), Path("pkg")]
WATCH_FILES = [Path("go.mod"), Path("go.sum"), Path("Makefile")]


def watched_files() -> list[Path]:
    files: list[Path] = []
    for directory in WATCH_DIRS:
        if directory.exists():
            files.extend(path for path in directory.rglob("*.go") if path.is_file())
    files.extend(path for path in WATCH_FILES if path.exists())
    return sorted(files)


def fingerprint() -> str:
    digest = hashlib.sha256()
    for path in watched_files():
        stat = path.stat()
        digest.update(str(path).encode())
        digest.update(str(stat.st_mtime_ns).encode())
        digest.update(str(stat.st_size).encode())
    return digest.hexdigest()


def build(bin_path: str, cmd_path: str) -> int:
    print(f"Rebuilding {bin_path} ...", flush=True)
    result = subprocess.run(["go", "build", "-o", bin_path, cmd_path], check=False)
    if result.returncode == 0:
        print(f"Built {bin_path}", flush=True)
    return result.returncode


def main() -> int:
    if len(sys.argv) != 3:
        print("usage: watch-build.py <bin> <cmd>", file=sys.stderr)
        return 2

    bin_path, cmd_path = sys.argv[1], sys.argv[2]
    print("Watching Go source files. Press Ctrl-C to stop.", flush=True)
    last = fingerprint()

    try:
        while True:
            time.sleep(1)
            current = fingerprint()
            if current == last:
                continue
            last = current
            build(bin_path, cmd_path)
    except KeyboardInterrupt:
        print("Stopped build watcher.", flush=True)
        return 0


if __name__ == "__main__":
    raise SystemExit(main())
