#!/usr/bin/env python3
"""Alternate before/after bytecode builds on an oracle-checked UTF-8 fixture."""
import argparse
import os
from pathlib import Path
import statistics
import subprocess
import time

root = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('before', type=Path)
p.add_argument('after', type=Path)
p.add_argument('--samples', type=int, default=3)
a = p.parse_args()
if a.samples < 1:
    p.error('samples must be positive')
binaries = [a.before.resolve(), a.after.resolve()]
for mode, expected in [('first', '10\n'), ('length', '10010\n')]:
    timings = [[], []]
    for i in range(a.samples):
        for k in ([0, 1] if i % 2 == 0 else [1, 0]):
            cmd = [str(binaries[k]), '--no-hints', '-b', 'bench/voxel-utf8.oak', mode]
            start = time.perf_counter()
            run = subprocess.run(cmd, cwd=root, env=dict(os.environ, GOMAXPROCS='1'), capture_output=True, text=True, check=True)
            timings[k].append((time.perf_counter() - start) * 1000)
            if run.stdout != expected:
                raise RuntimeError(f'{cmd}: expected {expected!r}, got {run.stdout!r}')
    def show(t):
        return f'{statistics.median(t):.2f} ({min(t):.2f}–{max(t):.2f})'
    print(f'{mode}: before {show(timings[0])} ms; after {show(timings[1])} ms', flush=True)
