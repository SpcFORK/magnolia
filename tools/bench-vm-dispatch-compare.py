#!/usr/bin/env python3
"""Compare whole-process bytecode workloads in two already-built executables.

Usage: python3 tools/bench-vm-dispatch-compare.py BEFORE AFTER --samples 5
Use --cases arith,fib,records,pipe to include the longer pipe workload.
Compilation is excluded; each output must match its independent checked-in
M5 oracle. Runs alternate order; GOMAXPROCS=1 applies to both binaries.
"""
import argparse
import os
from pathlib import Path
import statistics
import subprocess
import time

ROOT = Path(__file__).resolve().parent.parent
CASES = {
    'arith': 'arith=500000500042',
    'fib': 'fib=503283',
    'records': 'records=30005',
    'pipe': 'pipe=133346667',
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--samples', type=int, default=5)
    parser.add_argument('--cases', default='arith,fib,records')
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    cases = args.cases.split(',')
    if not cases or any(name not in CASES for name in cases) or len(set(cases)) != len(cases):
        parser.error('--cases must be a comma-separated list of distinct names: ' + ', '.join(CASES))
    binaries = {'before': args.before.resolve(), 'after': args.after.resolve()}
    env = dict(os.environ, GOMAXPROCS='1')
    for case in cases:
        values = {name: [] for name in binaries}
        for i in range(args.samples):
            order = ('before', 'after') if i % 2 == 0 else ('after', 'before')
            for name in order:
                command = [str(binaries[name]), '--no-hints', '-b', str(ROOT / 'bench/todo04/oak' / (case + '.oak'))]
                start = time.perf_counter()
                result = subprocess.run(command, cwd=ROOT, env=env, capture_output=True, text=True, timeout=180)
                elapsed = (time.perf_counter() - start) * 1000
                if result.returncode or result.stdout.strip() != CASES[case]:
                    raise SystemExit(f'{case} {name}: exit={result.returncode}, '
                                     f'stdout={result.stdout!r}, stderr={result.stderr!r}')
                values[name].append(elapsed)
        for name in binaries:
            sample = values[name]
            print(f'{case} {name}: median {statistics.median(sample):.1f} ms '
                  f'(range {min(sample):.1f}–{max(sample):.1f})', flush=True)


if __name__ == '__main__':
    main()
