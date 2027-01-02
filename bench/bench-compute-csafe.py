#!/usr/bin/env python3
"""Compare checked compute kernel-name sanitizers in fresh CLI processes.

Run on an otherwise idle host; timings include startup, imports, and hints.
"""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess
import time

ROOT = Path(__file__).resolve().parent.parent
CASES = {'short': ('bench/compute-csafe-short.oak', b'2400\n'),
         'long': ('bench/compute-csafe-long.oak', b'90000\n')}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--before', type=Path, required=True)
    parser.add_argument('--after', type=Path, required=True)
    parser.add_argument('--runs', type=int, default=5)
    args = parser.parse_args()
    if not 1 <= args.runs <= 30:
        parser.error('runs must be between 1 and 30')
    binaries = {'before': args.before.resolve(strict=True),
                'after': args.after.resolve(strict=True)}
    output = {'scope': 'fresh process including startup, imports and hints',
              'gomaxprocs': 1, 'runs': args.runs, 'cases': {}}
    env = dict(os.environ, GOMAXPROCS='1')
    for case, (entry, expected) in CASES.items():
        output['cases'][case] = {}
        for mode in ('-n', '-b'):
            times = {key: [] for key in binaries}
            for i in range(args.runs):
                order = ('before', 'after') if i % 2 == 0 else ('after', 'before')
                for key in order:
                    start = time.perf_counter()
                    result = subprocess.run([str(binaries[key]), mode, str(ROOT / entry)],
                                            cwd=ROOT, env=env, stdout=subprocess.PIPE,
                                            stderr=subprocess.PIPE, timeout=120, check=True)
                    elapsed = (time.perf_counter() - start) * 1000
                    if result.stdout != expected:
                        raise ValueError(f'{case} {mode} {key}: unexpected {result.stdout!r}')
                    times[key].append(elapsed)
            output['cases'][case][mode] = {
                key: {'samples_ms': values, 'median_ms': statistics.median(values),
                      'min_ms': min(values), 'max_ms': max(values)}
                for key, values in times.items()
            }
    print(json.dumps(output, indent=2))


if __name__ == '__main__':
    main()
