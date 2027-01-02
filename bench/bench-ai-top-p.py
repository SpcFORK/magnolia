#!/usr/bin/env python3
"""Compare checked top-p filtering paths in alternating fresh CLI processes."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess
import time

ROOT = Path(__file__).resolve().parent.parent
CASES = {
    'reference': 'bench/ai-top-p-reference.oak',
    'compute-1': 'bench/ai-top-p-compute.oak',
    'compute-4': 'bench/ai-top-p-compute-4.oak',
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', type=Path, required=True)
    parser.add_argument('--runs', type=int, default=5)
    args = parser.parse_args()
    if not 1 <= args.runs <= 30:
        parser.error('runs must be between 1 and 30')
    binary = args.binary.resolve(strict=True)
    output = {'scope': 'fresh process, includes startup, imports, filter and checksum',
              'gomaxprocs': 4, 'runs': args.runs, 'modes': {}}
    for mode in ('-n', '-b'):
        times = {key: [] for key in CASES}
        for i in range(args.runs):
            names = list(CASES)
            names = names[i % len(names):] + names[:i % len(names)]
            if i % 2:
                names.reverse()
            for name in names:
                start = time.perf_counter()
                result = subprocess.run([str(binary), '--no-hints', mode, str(ROOT / CASES[name])],
                                        cwd=ROOT, env=dict(os.environ, GOMAXPROCS='4'),
                                        stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                        timeout=120, check=True)
                elapsed = (time.perf_counter() - start) * 1000
                if result.stdout != b'9948\n':
                    raise ValueError(f'{mode} {name}: unexpected output {result.stdout!r}')
                times[name].append(elapsed)
        output['modes'][mode] = {name: {'samples': vals, 'median': statistics.median(vals),
                                       'min': min(vals), 'max': max(vals)}
                                 for name, vals in times.items()}
    print(json.dumps(output, indent=2))


if __name__ == '__main__':
    main()
