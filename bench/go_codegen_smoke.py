#!/usr/bin/env python3
"""Audit Go backend stages separately; generated files/logs stay outside Git.

Build Magnolia first, then:
  python3 bench/go_codegen_smoke.py --magnolia /tmp/magnolia --output /tmp/go-smoke
  python3 bench/go_codegen_smoke.py --magnolia /tmp/magnolia --output /tmp/go-smoke --filter std

Execution is opt-in: some repository tests require OS/GUI/network facilities.
A successful run means exit status zero, NOT that Oak's test assertions passed.
Use the explicit-oracle Go conformance tests for semantic correctness gates.
"""
import argparse
import json
from pathlib import Path
import subprocess
import time

ROOT = Path(__file__).resolve().parents[1]


def stage(command, log, timeout):
    started = time.monotonic()
    try:
        result = subprocess.run(command, cwd=ROOT, capture_output=True, timeout=timeout)
        log.write_bytes(result.stdout + result.stderr)
        return {"status": "pass" if result.returncode == 0 else "fail",
                "exit_code": result.returncode, "seconds": time.monotonic() - started,
                "log": log.name}
    except subprocess.TimeoutExpired as exc:
        log.write_bytes((exc.stdout or b"") + (exc.stderr or b""))
        return {"status": "timeout", "seconds": time.monotonic() - started, "log": log.name}
    except OSError as exc:
        log.write_text(str(exc))
        return {"status": "unavailable", "error": str(exc), "log": log.name}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--magnolia", required=True)
    parser.add_argument("--go", default="go")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--filter", default="", help="Substring of test filename")
    parser.add_argument("--timeout", type=float, default=120)
    parser.add_argument("--execute", action="store_true")
    parser.add_argument("--transpile-only", action="store_true")
    args = parser.parse_args()
    output = args.output.resolve()
    if output == ROOT or ROOT in output.parents:
        parser.error("--output must be outside the checkout (generated bundles are large)")
    output.mkdir(parents=True, exist_ok=True)
    report = {"revision": subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip(),
              "working_tree_dirty": bool(subprocess.check_output(["git", "status", "--porcelain"], cwd=ROOT)),
              "magnolia": str(Path(args.magnolia).resolve()),
              "timeout_seconds": args.timeout, "tests": []}
    for entry in sorted((ROOT / "test").glob("*.test.oak")):
        if args.filter not in entry.name:
            continue
        name = entry.name.removesuffix(".test.oak")
        bundle, native = output / (name + ".go"), output / (name + ".bin")
        # Never allow an earlier run's generated file to mask a build failure.
        bundle.unlink(missing_ok=True)
        native.unlink(missing_ok=True)
        row = {"name": name}
        row["transpile"] = stage([args.magnolia, "build", "--entry", str(entry),
                                  "--output", str(bundle), "--go"], output / (name + ".transpile.log"), args.timeout)
        if row["transpile"]["status"] == "pass" and not bundle.is_file():
            row["transpile"]["status"] = "missing-output"
        if row["transpile"]["status"] == "pass" and not args.transpile_only:
            row["compile"] = stage([args.go, "build", "-o", str(native), str(bundle)],
                                   output / (name + ".compile.log"), args.timeout)
            if row["compile"]["status"] == "pass" and args.execute:
                row["execute"] = stage([str(native)], output / (name + ".execute.log"), args.timeout)
        report["tests"].append(row)
        # Persist after every case so interruption does not erase completed evidence.
        (output / "results.json").write_text(json.dumps(report, indent=2) + "\n")
        print(name, {k: v["status"] for k, v in row.items() if isinstance(v, dict)}, flush=True)
    if not report["tests"]:
        print("No tests matched; nothing verified.", flush=True)
        return 1
    failed = any(item["status"] != "pass" for row in report["tests"]
                 for item in row.values() if isinstance(item, dict))
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())
