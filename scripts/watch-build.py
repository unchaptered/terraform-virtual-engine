#!/usr/bin/env python3
"""Watch project source files, rebuild the local binary on change, and refresh demo selection."""

from __future__ import annotations

import hashlib
import os
import subprocess
import sys
import time
from pathlib import Path

WATCH_DIRS = [Path("cmd"), Path("pkg"), Path("app/dashboard"), Path("scripts")]
WATCH_FILES = [Path("go.mod"), Path("go.sum"), Path("Makefile")]


def watched_files() -> list[Path]:
    files: list[Path] = []
    for directory in WATCH_DIRS:
        if directory.exists():
            files.extend(path for path in directory.rglob("*") if path.is_file())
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


def current_default(default_demo_dir: str, selected_demo_file: Path) -> str:
    if selected_demo_file.exists():
        selected = selected_demo_file.read_text(encoding="utf-8").strip()
        if selected:
            return selected
    return default_demo_dir


def select_demo_dir(default_demo_dir: str, selected_demo_file: Path) -> None:
    if not sys.stdin.isatty():
        return

    selected_demo_file.parent.mkdir(parents=True, exist_ok=True)
    default_dir = current_default(default_demo_dir, selected_demo_file)
    result = subprocess.run(
        ["scripts/select-demo-dir.sh", default_dir, "true", "test/terraform"],
        check=False,
        text=True,
        stdout=subprocess.PIPE,
    )
    if result.returncode != 0:
        print("Terraform test dir selection skipped after invalid input.", flush=True)
        return

    selected = result.stdout.strip()
    if selected:
        selected_demo_file.write_text(selected + "\n", encoding="utf-8")
        print(f"Selected Terraform dir: {selected}", flush=True)


def main() -> int:
    if len(sys.argv) != 5:
        print("usage: watch-build.py <bin> <cmd> <default-demo-dir> <selected-demo-file>", file=sys.stderr)
        return 2

    bin_path, cmd_path, default_demo_dir, selected_demo_file = sys.argv[1], sys.argv[2], sys.argv[3], Path(sys.argv[4])
    print("Watching project source files. Press Ctrl-C to stop.", flush=True)
    last = fingerprint()

    try:
        while True:
            time.sleep(1)
            current = fingerprint()
            if current == last:
                continue
            last = current
            if build(bin_path, cmd_path) == 0:
                select_demo_dir(default_demo_dir, selected_demo_file)
    except KeyboardInterrupt:
        print("Stopped build watcher.", flush=True)
        return 0


if __name__ == "__main__":
    raise SystemExit(main())
