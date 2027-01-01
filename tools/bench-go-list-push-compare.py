#!/usr/bin/env python3
"""Compare generated-Go list push costs using two already-built Magnolia CLIs.

Builds each bundle once, warms it, then alternates checked full-process runs.
This is a focused regression measurement, not a language-wide benchmark.
"""
import argparse
import os
from pathlib import Path
import statistics
import subprocess
import tempfile
import time

ROOT = Path(__file__).resolve().parent.parent
EXPECTED = 'push=300000:0:299999'


def checked(args, env):
    result = subprocess.run(args, cwd=ROOT, env=env, capture_output=True, text=True, timeout=180)
    if result.returncode:
        raise SystemExit(f'{args!r} exited {result.returncode}:\n{result.stdout}\n{result.stderr}')
    return result.stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--samples', type=int, default=11)
    parser.add_argument('--warmups', type=int, default=2)
    args = parser.parse_args()
    if args.samples < 1 or args.warmups < 0:
        parser.error('samples must be positive and warmups non-negative')
    env = dict(os.environ, GOMAXPROCS='1')
    with tempfile.TemporaryDirectory(prefix='magnolia-push-bench-') as directory:
        work = Path(directory)
        bins = {}
        for name, cli in (('before', args.before.resolve()), ('after', args.after.resolve())):
            source = work / f'{name}.go'
            binary = work / (name + ('.exe' if os.name == 'nt' else ''))
            checked([str(cli), '--no-hints', 'build', '--entry', str(ROOT / 'tools/bench-go-list-push.oak'), '--output', str(source), '--go'], env)
            checked(['go', 'build', '-o', str(binary), str(source)], env)
            bins[name] = binary
        values = {name: [] for name in bins}
        for i in range(args.warmups + args.samples):
            for name in (('before', 'after') if i % 2 == 0 else ('after', 'before')):
                start = time.perf_counter()
                out = checked([str(bins[name])], env)
                elapsed = (time.perf_counter() - start) * 1000
                if out.strip() != EXPECTED:
                    raise SystemExit(f'{name}: expected {EXPECTED!r}, got {out!r}')
                if i >= args.warmups:
                    values[name].append(elapsed)
        for name, times in values.items():
            print(f'{name}: median {statistics.median(times):.3f} ms '
                  f'(range {min(times):.3f}–{max(times):.3f}); {len(times)} samples')


if __name__ == '__main__':
    main()
