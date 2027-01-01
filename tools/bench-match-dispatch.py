#!/usr/bin/env python3
"""Oracle-check and alternate two Magnolia binaries on match dispatch.

The fixture includes process startup, module loading, list spreading, loop and
callback overhead, not only the dispatch operation. Run without concurrent
work. The binaries must embed the respective library implementations.
"""
import argparse
import os
from pathlib import Path
import statistics
import subprocess
import time

ROOT = Path(__file__).resolve().parent.parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('before', type=Path)
parser.add_argument('after', type=Path)
parser.add_argument('--samples', type=int, default=5)
parser.add_argument('--iterations', type=int, default=400)
args = parser.parse_args()
if args.samples < 1 or args.iterations < 1:
    parser.error('samples and iterations must be positive')
bins = [args.before.resolve(), args.after.resolve()]
env = dict(os.environ, GOMAXPROCS='1')
for mode in ('-n', '-b'):
    for target in (0, 32, 63, 99):
        times = [[], []]
        for sample in range(args.samples):
            for which in ([0, 1] if sample % 2 == 0 else [1, 0]):
                cmd = [str(bins[which]), '--no-hints', mode, 'bench/match-dispatch.oak', str(target), str(args.iterations)]
                start = time.perf_counter()
                run = subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True, check=True)
                elapsed = 1000 * (time.perf_counter() - start)
                expected = str(args.iterations if target < 64 else 0) + '\n'
                if run.stdout != expected:
                    raise RuntimeError(f'bad oracle for {cmd}: {run.stdout!r}')
                times[which].append(elapsed)
        def show(values):
            return f'{statistics.median(values):.2f} ({min(values):.2f}–{max(values):.2f})'
        print(f'{mode} target={target}: before {show(times[0])} ms; after {show(times[1])} ms', flush=True)
