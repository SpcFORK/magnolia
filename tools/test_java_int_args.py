#!/usr/bin/env python3
"""Deterministic differential test of the bounded Java integer adapter.

The oracle is independent Python 32-bit arithmetic, not a reference JDK.
"""
import argparse
import json
import random
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True)
p.add_argument('--backends', nargs='+', choices=('native', 'bytecode', 'js', 'go'), default=('native', 'bytecode'))
a = p.parse_args()
cli = a.magnolia.resolve()
rng = random.Random(0x4A415641)
bounds = [-2147483648, -2147483647, -1, 0, 1, 2147483646, 2147483647]
vectors = [(bounds[i], bounds[-1-i], bounds[(i * 3) % len(bounds)]) for i in range(len(bounds))]
vectors += [tuple(rng.randint(-2147483648, 2147483647) for _ in range(3)) for _ in range(33)]
def i32(value): return (value + 2**31) % 2**32 - 2**31
expected = [i32(i32(x + y) * z + 7) for x, y, z in vectors]
lines = ','.join('[' + ','.join(str(x) for x in row) + ']' for row in vectors)
source = """f := import('foreign-java')
src := 'public class Demo { public static int mix(int x, int y, int z) { return add(x, y) * z + base(); } public static int base() { return 7; } public static int add(int a, int b) { return a + b; } }'
method := f.loadSource('Demo.java', src, 'mix', '(III)I')
rows := %s
out := []
rows |> import('std').each(fn(row) out << method.call(row.0, row.1, row.2).value)
print(string(out) + '\\n')
""" % ('[' + lines + ']')
with tempfile.TemporaryDirectory(prefix='magnolia-java-ints-') as td:
    work = Path(td)
    oak = work / 'test.oak'
    oak.write_text(source)
    for backend in a.backends:
        if backend in ('native', 'bytecode'):
            command = [str(cli), '--no-hints', '-n' if backend == 'native' else '-b', str(oak)]
        else:
            target = work / ('test.js' if backend == 'js' else 'test.go')
            build = [str(cli), '--no-hints', 'build', '--web' if backend == 'js' else '--go', '--entry', str(oak), '--output', str(target)]
            subprocess.run(build, cwd=ROOT, check=True, capture_output=True, text=True, timeout=180)
            command = ['node', str(target)] if backend == 'js' else ['go', 'run', str(target)]
        run = subprocess.run(command, cwd=ROOT, check=True, capture_output=True, text=True, timeout=180)
        got = json.loads(run.stdout)
        if got != expected:
            for i, (x, y) in enumerate(zip(got, expected)):
                if x != y: raise AssertionError(f'{backend}: vector {i} {vectors[i]} got {x}, want {y}')
            raise AssertionError(f'{backend}: {len(got)} results, wanted {len(expected)}')
        print(f'{backend}: {len(vectors)} 32-bit vectors matched Python oracle', flush=True)
