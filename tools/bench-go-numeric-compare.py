#!/usr/bin/env python3
"""Build and compare generated-Go arithmetic before/after binaries.

Usage: python3 tools/bench-go-numeric-compare.py BEFORE AFTER [--samples 11]
If g++ is on PATH, an independent C++ arithmetic reference is also timed.
Each process is checked against the expected output; build time is excluded.
"""
import argparse
import os
import shutil
import statistics
import subprocess
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
CASES = {
    'arith': ('bench/todo04/oak/arith.oak', 'arith=500000500042'),
    'mod': ('tools/bench-go-modulo.oak', 'mod=959998900'),
}


def checked(command, cwd=ROOT):
    result = subprocess.run(command, cwd=cwd, capture_output=True, text=True, timeout=180)
    if result.returncode:
        raise SystemExit(f'{command!r} failed ({result.returncode}):\n{result.stdout}\n{result.stderr}')
    return result.stdout


def measure(binary, expected):
    start = time.perf_counter()
    output = checked([str(binary)])
    elapsed = (time.perf_counter() - start) * 1000
    if output.strip() != expected:
        raise SystemExit(f'{binary}: expected {expected!r}, got {output!r}')
    return elapsed


def report(label, values):
    print(f'{label}: median {statistics.median(values):.3f} ms '
          f'(range {min(values):.3f}–{max(values):.3f})', flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--samples', type=int, default=11)
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    go = shutil.which('go')
    if not go:
        raise SystemExit('Go is required')
    clis = {'before': args.before.resolve(), 'after': args.after.resolve()}
    with tempfile.TemporaryDirectory(prefix='magnolia-numeric-bench-') as td:
        work = Path(td)
        suffix = '.exe' if os.name == 'nt' else ''
        executables = {}
        for case, (source, _) in CASES.items():
            executables[case] = {}
            for name, cli in clis.items():
                generated, binary = work / f'{case}-{name}.go', work / f'{case}-{name}{suffix}'
                checked([str(cli), '--no-hints', 'build', '--entry', str(ROOT / source),
                         '--output', str(generated), '--go'])
                checked([go, 'build', '-o', str(binary), str(generated)])
                executables[case][name] = binary
        cpp = shutil.which('g++')
        reference = work / f'arith-cpp{suffix}'
        if cpp:
            checked([cpp, '-O3', '-std=c++20', str(ROOT / 'bench/todo04/cpp/arith.cpp'), '-o', str(reference)])
        else:
            print('C++ reference skipped: g++ not found', flush=True)
        for case, (_, expected) in CASES.items():
            values = {name: [] for name in clis}
            for i in range(args.samples):
                order = ('before', 'after') if i % 2 == 0 else ('after', 'before')
                for name in order:
                    values[name].append(measure(executables[case][name], expected))
            for name in clis:
                report(f'{case} {name}', values[name])
        if cpp:
            values = {'generated Go': [], 'C++': []}
            paths = {'generated Go': executables['arith']['after'], 'C++': reference}
            for i in range(args.samples):
                order = ('generated Go', 'C++') if i % 2 == 0 else ('C++', 'generated Go')
                for name in order:
                    values[name].append(measure(paths[name], CASES['arith'][1]))
            for name in paths:
                report(f'arith {name}', values[name])


if __name__ == '__main__':
    main()
