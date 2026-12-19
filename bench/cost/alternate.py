#!/usr/bin/env python3
"""Alternate already-built Go benchmark binaries; never build during timing.

The binaries must implement matching fixtures and independent oracle tests.
AB/BA order reverses each round. Results are descriptive, not significance tests.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import subprocess

from run import parse_benchmarks, run, summarize


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--before", type=Path, required=True)
    parser.add_argument("--after", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--bench", default="^BenchmarkEntityRuntime$/interop_(acyclic|cycle)$")
    parser.add_argument("--oracle", default="^TestEntityCostOracles$")
    parser.add_argument("--count", type=int, default=7)
    parser.add_argument("--benchtime", default="250ms")
    args = parser.parse_args()
    if args.count < 1:
        parser.error("--count must be positive")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=False)
    bins = {"before": args.before.resolve(), "after": args.after.resolve()}
    env = dict(os.environ, GOMAXPROCS="1")
    metadata = {"platform": platform.platform(), "gomaxprocs": 1,
                "cpu_affinity": sorted(os.sched_getaffinity(0)) if hasattr(os, "sched_getaffinity") else None,
                "binary_sha256": {k: digest(v) for k, v in bins.items()},
                "bench": args.bench, "oracle": args.oracle, "benchtime": args.benchtime,
                "count": args.count}
    for label, binary in bins.items():
        text = run([binary, "-test.run=" + args.oracle, "-test.count=1"], output / (label + "-oracle.log"), env=env)
        if "no tests to run" in text:
            raise RuntimeError(f"{label}: no oracle tests matched")
    samples = {label: [] for label in bins}
    expected = None
    order = []
    for round_number in range(args.count):
        labels = ["before", "after"] if round_number % 2 == 0 else ["after", "before"]
        for label in labels:
            text = run([bins[label], "-test.run=^$", "-test.bench=" + args.bench,
                        "-test.benchtime=" + args.benchtime, "-test.count=1", "-test.cpu=1", "-test.benchmem"],
                       output / f"{round_number}-{label}.log", env=env)
            records = parse_benchmarks(text)
            names = {r["benchmark"] for r in records}
            if not names or len(names) != len(records):
                raise RuntimeError("empty or duplicate benchmarks in a round")
            if expected is None:
                expected = names
            if names != expected:
                raise RuntimeError("before/after benchmark groups do not match")
            samples[label] += records
            order.append({"round": round_number, "variant": label})
    result = {"schema": 1, "method": "alternating-AB-BA-descriptive", "provenance": metadata,
              "order": order, "samples": samples,
              "summary": {k: summarize(v) for k, v in samples.items()}}
    (output / "results.json").write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")
    for name in sorted(expected):
        a = result["summary"]["before"][name]["metrics"]
        b = result["summary"]["after"][name]["metrics"]
        print(f'{name}: median {a["ns/op"]["median"]:g} -> {b["ns/op"]["median"]:g} ns/op; '
              f'allocations {a["allocs/op"]["median"]:g} -> {b["allocs/op"]["median"]:g}')


if __name__ == "__main__":
    try:
        main()
    except (OSError, subprocess.SubprocessError, RuntimeError, ValueError) as exc:
        raise SystemExit(f"entity-cost alternate: {exc}")
