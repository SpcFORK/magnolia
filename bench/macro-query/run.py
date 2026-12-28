#!/usr/bin/env python3
"""Compare equivalent query-workload checksums and whole-process wall times.

Usage: python3 bench/macro-query/run.py OLD_MAG NEW_MAG GOOSE_EXE CPP_EXE C_EXE
Build native binaries first; see README.md. Runs are interleaved and include
process startup. This diagnostic does not establish whole-language rankings.
"""
import statistics
import subprocess
import sys
import time

if len(sys.argv) != 6:
    raise SystemExit(__doc__)
old, new, goose, cpp, cbin = sys.argv[1:]
workload = "bench/macro-query/workload.oak"
commands = {
    "oak-interpreter": [new, "--no-hints", workload],
    "oak-bytecode-before": [old, "--no-hints", "-b", workload],
    "oak-bytecode-after": [new, "--no-hints", "-b", workload],
    "oak-generated-c": [cbin],
    "goose": [goose],
    "c++": [cpp],
}
expected = "query=666733332"
times = {name: [] for name in commands}
names = list(commands)
for iteration in range(5):
    # Rotate to avoid always favoring the first measured process.
    order = names[iteration:] + names[:iteration]
    for name in order:
        start = time.perf_counter()
        result = subprocess.run(commands[name], check=True, capture_output=True, text=True)
        elapsed = (time.perf_counter() - start) * 1000
        if result.stdout.strip() != expected:
            raise SystemExit(f"{name}: bad checksum {result.stdout!r}; stderr={result.stderr!r}")
        times[name].append(elapsed)
for name, samples in times.items():
    print(f"{name}: median={statistics.median(samples):.3f} ms "
          f"range={min(samples):.3f}..{max(samples):.3f} ms checksum={expected}")
