#!/usr/bin/env python3
"""Alternating checked fresh-Node comparison of two generated browser bundles."""
import argparse
import hashlib
import json
from pathlib import Path
import platform
import statistics
import subprocess

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('before', type=Path)
p.add_argument('after', type=Path)
p.add_argument('html', type=Path)
p.add_argument('--samples', type=int, default=5)
p.add_argument('--iterations', type=int, default=50)
p.add_argument('--output', type=Path)
a = p.parse_args()
if a.samples < 1 or a.iterations < 1: p.error('samples and iterations must be positive')
bundles = [a.before.resolve(), a.after.resolve()]
fixture = a.html.resolve()
rows = [[], []]
for sample in range(a.samples):
    for i in ((0, 1) if sample % 2 == 0 else (1, 0)):
        proc = subprocess.run(['node', str(ROOT / 'tools/bench-browser-redraw.mjs'), str(bundles[i]), str(fixture), str(a.iterations)],
                              cwd=ROOT, check=True, capture_output=True, text=True, timeout=120)
        rows[i].append(json.loads(proc.stdout))
reference = rows[0][0]
for side in rows:
    for run in side:
        for key in ('html_sha256', 'title', 'lines', 'links', 'scripts'):
            if run[key] != reference[key]: raise ValueError(f'changed fixture result: {key}')
        for name in ('tall', 'scroll'):
            if run['results'][name]['hash'] != reference['results'][name]['hash']:
                raise ValueError(f'changed draw-list output: {name}')
for name in ('tall', 'scroll'):
    for label, side in zip(('before', 'after'), rows):
        values = [run['results'][name]['ms_per_draw'] for run in side]
        print(f'{name} {label}: median {statistics.median(values):.3f} ms/draw (range {min(values):.3f}–{max(values):.3f})')
report = {'platform': platform.platform(), 'bundle_sha256': [hashlib.sha256(x.read_bytes()).hexdigest() for x in bundles],
          'samples': a.samples, 'iterations': a.iterations, 'before': rows[0], 'after': rows[1]}
if a.output:
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2) + '\n')
