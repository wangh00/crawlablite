#!/usr/bin/env python3
"""Run release-focused regressions and builds locally, without deploying anything."""
import argparse
import hashlib
from importlib.metadata import PackageNotFoundError, version
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parents[1]
ENCRYPTED_SHA256 = "a27812fd42090ee7ed2820b759e33fdb0f9cfa3f383945112c19bde4f81fef13"
NODE_SUITES = (
    "test_yearbook_ui", "test_yearbook_preview_ui", "test_yearbook_help_copy", "test_yearbook_report_ui",
    "test_project_sync_ui", "test_project_sync_protocol",
    "test_schedule_ui",
)


def release_version():
    expected = (ROOT / "VERSION").read_text(encoding="utf-8").strip()
    if not re.fullmatch(r"\d+\.\d+\.\d+", expected):
        raise ValueError("VERSION must contain the release number (x.y.z)")
    for relative, pattern in (
        ("Dockerfile", r"^ARG APP_VERSION=(\S+)\s*$"),
        ("backend/conf/config.yml", r"^version:\s+v?(\S+)\s*$"),
    ):
        values = re.findall(pattern, (ROOT / relative).read_text(encoding="utf-8"), flags=re.MULTILINE)
        if values != [expected]:
            raise ValueError(f"{relative} version must match VERSION ({expected})")
    return expected


def check_tools():
    if sys.version_info < (3, 11):
        raise ValueError("Use Python 3.11+ with tools/yearbook/requirements.txt installed")
    missing = []
    for line in (ROOT / "tools/yearbook/requirements.txt").read_text(encoding="utf-8").splitlines():
        line = line.partition("#")[0].strip()
        if not line:
            continue
        package, required = line.split("==", 1)
        try:
            have = version(package)
        except PackageNotFoundError:
            have = "not installed"
        if have != required:
            missing.append(f"{line} (found {have})")
    if missing:
        raise ValueError("Install the pinned tool environment first: " + "; ".join(missing))
    go, node = shutil.which("go"), shutil.which("node")
    vite = ROOT / "frontend/node_modules/vite/bin/vite.js"
    if not go or not node or not vite.is_file():
        raise ValueError("Go, Node and npm --prefix frontend ci are required before this check")
    return go, node, vite


def run(title, command, env, cwd=ROOT):
    print(f"\n== {title} ==", flush=True)
    subprocess.run(command, cwd=cwd, env=env, check=True)


def check_fixture_dirs(legacy, continuations):
    fixtures = ROOT / "tools/fixtures"
    if legacy:
        names = json.loads((fixtures / "yearbook-legacy.json").read_text(encoding="utf-8"))
        for name in names:
            if not (legacy / name).is_file():
                raise ValueError(f"Missing frozen legacy sample: {name}")
    if continuations:
        entries = json.loads((fixtures / "yearbook-continuations.json").read_text(encoding="utf-8"))
        for entry in entries:
            name = entry["name"]
            if not any((folder / name).is_file() for folder in (continuations, continuations / "mixed-layout-0446")):
                raise ValueError(f"Missing frozen continuation sample: {name}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--encrypted-xls", type=Path, help="Frozen default-password XLS fixture (fixed SHA-256)")
    mode.add_argument("--synthetic-only", action="store_true", help="Explicitly skip the real encrypted fixture")
    parser.add_argument("--legacy-dir", type=Path, help="Optional directory of frozen legacy workbook fixtures")
    parser.add_argument("--continuations-dir", type=Path, help="Optional directory of frozen continuation fixtures")
    args = parser.parse_args()
    try:
        expected = release_version()
        go, node, vite = check_tools()
        encrypted = args.encrypted_xls.resolve(strict=True) if args.encrypted_xls else None
        if encrypted:
            with encrypted.open("rb") as source:
                if hashlib.file_digest(source, "sha256").hexdigest() != ENCRYPTED_SHA256:
                    raise ValueError("Encrypted sample does not match the frozen default-password XLS")
        legacy = args.legacy_dir.resolve(strict=True) if args.legacy_dir else None
        continuations = args.continuations_dir.resolve(strict=True) if args.continuations_dir else None
        if any(path and not path.is_dir() for path in (legacy, continuations)):
            raise ValueError("Fixture directories must be directories")
        check_fixture_dirs(legacy, continuations)
        print(f"Crawlablite {expected} | encrypted fixture: {'included' if encrypted else 'NOT run (synthetic only)'}",
              flush=True)
        print(f"Optional legacy and continuation fixtures: {'included' if legacy else 'not supplied'}, "
              f"{'included' if continuations else 'not supplied'}", flush=True)
        env = {key: value for key, value in os.environ.items()
               if not key.upper().startswith("CRAWLABLITE_") and key.upper() not in {"PYTHONPATH", "PYTHONHOME"}}
        env.update(
            CRAWLABLITE_TEST_YEARBOOK_PYTHON=sys.executable,
            CRAWLABLITE_TEST_SYNC_PYTHON=sys.executable,
            CRAWLABLITE_TEST_SYNC_NODE=node,
            CRAWLABLITE_BUILD_SOURCEMAP="false",
            GOWORK=str(ROOT / "go.work"),
            PYTHONDONTWRITEBYTECODE="1",
            PYTHONUTF8="1",
        )
        python = [sys.executable, "-B", "-X", "utf8"]
        with TemporaryDirectory(prefix="crawlablite-release-check-") as directory:
            temp = Path(directory)
            # Explicit paths suppress the older tests' fallbacks into personal directories.
            env.update(
                CRAWLABLITE_TEST_YEARBOOK_LEGACY_DIR=str(legacy or temp / "no-legacy-fixtures"),
                CRAWLABLITE_TEST_YEARBOOK_CONTINUATIONS_DIR=str(continuations or temp / "no-continuation-fixtures"),
            )
            if encrypted:
                env["CRAWLABLITE_TEST_YEARBOOK_XLS"] = str(encrypted)
            python_env = {**env, "CRAWLABLITE_TEST_YEARBOOK_XLS": str(encrypted or temp / "no-encrypted-fixture.xls")}
            run("Yearbook / Python", python + ["-m", "unittest", "discover", "-s", "tools", "-p", "test_yearbook*.py", "-v"], python_env)
            run("Project sync / Python", python + ["-m", "unittest", "discover", "-s", "tools", "-p", "test_project_sync.py", "-v"], env)
            run("Yearbook, project sync and schedules / Go and isolated HTTP",
                [go, "test", "./core/yearbook", "./core/projectsync", "./core/schedule", "./core/controllers",
                 "-run", "^(TestYearbook|TestProjectSync|TestSchedule)", "-count=1", "-timeout=150s", "-v"], env)
            for suite in NODE_SUITES:
                run(suite, [node, f"tools/{suite}.cjs"], env)
            binary = temp / ("crawlablite.exe" if os.name == "nt" else "crawlablite")
            run("Backend build", [go, "build", "-trimpath", "-o", str(binary), "./backend"], env)
            run("Frontend build", [node, str(vite), "build", "--outDir", str(temp / "dist")], env, ROOT / "frontend")
        print("Local checks passed. No services or deployment artifacts were changed.", flush=True)
        return 0
    except (ValueError, OSError, subprocess.CalledProcessError) as err:
        print(f"Release check failed: {err}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
