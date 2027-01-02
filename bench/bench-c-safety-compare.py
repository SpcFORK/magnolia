#!/usr/bin/env python3
"""Compare generated C before/after a safety change on checked workloads.

The program builds before measurement, alternates binaries and checks every
output. Timings include process startup. These results are workload-specific.
"""
import argparse
import hashlib
import os
from pathlib import Path
import statistics
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('before', type=Path)
p.add_argument('after', type=Path)
p.add_argument('--samples', type=int, default=5)
a = p.parse_args()
if a.samples < 1: p.error('samples must be positive')
env = dict(os.environ, GOMAXPROCS='1')
clis = [a.before.resolve(), a.after.resolve()]
for label, path in zip(('before', 'after'), clis):
    print(f'{label} SHA-256 {hashlib.sha256(path.read_bytes()).hexdigest()}', flush=True)
def checked(cmd, timeout=180):
    run = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True, timeout=timeout, check=True)
    return run.stdout

n = 1000000
x = 1
for _ in range(n): x = (x * 17 + 23) % 104729
cases = [('recurrence', ROOT / 'bench/language-snapshot/recurrence.oak', ['dummy', str(n)], f'{x}\n'),
         ('fib', ROOT / 'bench/todo04/oak/fib.oak', [], 'fib=503283')]
with tempfile.TemporaryDirectory(prefix='c-safety-bench-') as directory:
    directory = Path(directory)
    for name, source, args, expected in cases:
        bins = []
        for i, cli in enumerate(clis):
            generated, binary = directory / f'{name}-{i}.c', directory / f'{name}-{i}'
            checked([str(cli), '--no-hints', 'build', '--c', '--entry', str(source), '--output', str(generated)])
            checked(['gcc', '-O2', str(generated), '-lm', '-o', str(binary)])
            bins.append(binary)
        values = [[], []]
        for i in range(a.samples):
            for k in ([0, 1] if i % 2 == 0 else [1, 0]):
                start = time.perf_counter()
                actual = checked([str(bins[k]), *args])
                elapsed = 1000 * (time.perf_counter() - start)
                if actual != expected:
                    raise AssertionError(f'{name} {k}: {actual!r} != {expected!r}')
                values[k].append(elapsed)
        for label, times in zip(('before', 'after'), values):
            print(f'{name} {label}: median {statistics.median(times):.2f} ms '
                  f'(range {min(times):.2f}–{max(times):.2f})', flush=True)
