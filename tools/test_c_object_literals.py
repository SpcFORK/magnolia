#!/usr/bin/env python3
"""Differentially test generated-C object literals against the native engine."""
import argparse
import os
from pathlib import Path
import random
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True)
p.add_argument('--cases', type=int, default=30)
a = p.parse_args()
if a.cases < 1 or a.cases > 200:
    p.error('cases must be between 1 and 200')
cli = a.magnolia.resolve()
env = dict(os.environ, GOMAXPROCS='1')
rng = random.Random(309147)
lines = ["trace := []", "fn mark(n, value) { trace << n, value }", "fn empty() _"]
lines.extend(f"k{i} := 'k{i}'" for i in range(16))
sequence = 0
for case in range(a.cases):
    # This includes empty, small, large, static-only and mixed literals.
    n = [0, 1, 3, 12, 25][case % 5]
    static = case % 2 == 0
    entries = []
    for _ in range(n):
        k = rng.randrange(16)
        kind = rng.choice(('identifier', 'string') if static else ('identifier', 'string', 'computed'))
        key = {'identifier': f'k{k}', 'string': f"'k{k}'", 'computed': f'(k{k})'}[kind]
        value = rng.choice(('empty()', '?', 'true', 'false', f"'v{rng.randrange(5)}'", str(rng.randrange(-8, 9))))
        entries.append(f'{key}: mark({sequence}, {value})')
        sequence += 1
    lines.append(f"o{case} := {{{', '.join(entries)}}}")
    lines.append(f'print(string([len(o{case}), o{case}]) + \'\\n\')')
    # Exercise the transition from literal insertion to ordinary deletion.
    lines.append(f'o{case}.(k{rng.randrange(16)}) <- _')
    lines.append(f'print(string([len(o{case}), o{case}]) + \'\\n\')')
lines.append("print(string(trace) + '\\n')")
source = '\n'.join(lines) + '\n'

def run(cmd):
    return subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, text=True, check=True, timeout=180).stdout

with tempfile.TemporaryDirectory(prefix='magnolia-object-diff-') as td:
    d = Path(td)
    oak = d / 'literals.oak'
    oak.write_text(source)
    expected = run([str(cli), '--no-hints', str(oak)])
    for optimized in (True, False):
        c = d / ('optimized.c' if optimized else 'unoptimized.c')
        exe = d / ('optimized' if optimized else 'unoptimized')
        command = [str(cli), '--no-hints', 'build']
        if not optimized:
            command.append('--no-optimize')
        command += ['--c', '--entry', str(oak), '--output', str(c)]
        run(command)
        run(['gcc', '-O1', str(c), '-lm', '-o', str(exe)])
        actual = run([str(exe)])
        if actual != expected:
            import difflib
            print(''.join(difflib.unified_diff(expected.splitlines(True), actual.splitlines(True),
                                               fromfile='native', tofile='optimized C' if optimized else 'unoptimized C')))
            raise SystemExit(1)
        print(f'{a.cases} deterministic object cases: {"optimized" if optimized else "unoptimized"} C matches native')
