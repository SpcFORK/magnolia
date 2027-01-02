#!/usr/bin/env python3
"""Alternate fresh CLI processes for a checked CPU compositor workload.

Build both Magnolia binaries before running; do not run concurrent workloads.
This measures end-to-end wall time, including startup and imports.
"""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess
import time

ROOT = Path(__file__).resolve().parent.parent
ENTRY = ROOT / 'bench/gui-composite.oak'
EXPECTED = b'composite-ok\n'


def run(binary, mode):
    env = dict(os.environ, GOMAXPROCS='1')
    start = time.perf_counter()
    result = subprocess.run([str(binary), '--no-hints', mode, str(ENTRY)], cwd=ROOT,
                            stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                            env=env, timeout=120, check=True)
    elapsed = time.perf_counter() - start
    if result.stdout != EXPECTED:
        raise ValueError(f'{binary} {mode}: unexpected output {result.stdout!r}')
    return elapsed * 1000


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--before', type=Path, required=True)
    parser.add_argument('--after', type=Path, required=True)
    parser.add_argument('--runs', type=int, default=5)
    args = parser.parse_args()
    if not 1 <= args.runs <= 30:
        parser.error('runs must be between 1 and 30')
    bins = {'before': args.before.resolve(strict=True), 'after': args.after.resolve(strict=True)}
    output = {'workload': str(ENTRY.relative_to(ROOT)), 'unit': 'ms', 'runs': args.runs,
              'scope': 'fresh process, including startup and imports', 'gomaxprocs': 1, 'modes': {}}
    for mode in ('-n', '-b'):
        times = {'before': [], 'after': []}
        for i in range(args.runs):
            for name in (('before', 'after') if i % 2 == 0 else ('after', 'before')):
                times[name].append(run(bins[name], mode))
        output['modes'][mode] = {name: {'samples': vals, 'median': statistics.median(vals),
                                         'min': min(vals), 'max': max(vals)}
                                 for name, vals in times.items()}
    print(json.dumps(output, indent=2))


if __name__ == '__main__':
    main()
