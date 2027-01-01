#!/usr/bin/env python3
"""Differentially test UTF-8 boundaries against Python's strict decoder.

Random seed and invalid-byte fallback are fixed. Generated programs are built
and executed; a failed build, malformed output or mismatch exits nonzero.
"""
import argparse
import ast
from pathlib import Path
import random
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--magnolia', required=True, type=Path)
parser.add_argument('--backends', nargs='+', choices=['native', 'bytecode', 'js', 'go', 'c'], default=['native', 'bytecode', 'js', 'go', 'c'])
args = parser.parse_args()
mg = str(args.magnolia.resolve())
randomizer = random.Random(0x6d67)
samples = [b'', b'\0', 'Tést © £10'.encode(), 'a😀éz'.encode(), bytes([0xc0, 0x80]), bytes([0xed, 0xa0, 0x80])]
chars = ['a', '\0', 'é', '世', '😀', '\u0301', '\U0010ffff']
for _ in range(80):
    samples.append(''.join(randomizer.choice(chars) for _ in range(randomizer.randrange(0, 18))).encode('utf-8'))
for _ in range(80):
    samples.append(bytes(randomizer.randrange(256) for _ in range(randomizer.randrange(0, 24))))

def expected_offsets(raw):
    positions = [0]
    i = 0
    while i < len(raw):
        width = 1
        for n in range(1, 5):
            try:
                decoded = raw[i:i+n].decode('utf-8', 'strict')
            except UnicodeDecodeError:
                continue
            if len(decoded) == 1:
                width = n
                break
        i += width
        positions.append(i)
    return positions

expected = []
for raw in samples:
    offsets = expected_offsets(raw)
    n = len(offsets) - 1
    index = n // 2
    span = [offsets[index], offsets[index + 1]] if index < n else [len(raw), len(raw)]
    expected.append([offsets, n, span])

literal = '[' + ','.join('[' + ','.join(map(str, raw)) + ']' for raw in samples) + ']'
source = """u := import('unicode-utf8-index')
std := import('std')
samples := %s
result := samples |> std.map(fn(raw) {
 s := bits(raw)
 n := u.count(s)
 [u.offsets(s), n, u.span(s, int(n / 2))]
})
print(string(result) + '\\n')
""" % literal
(ROOT / 'tmp').mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix='utf8-oracle-', dir=ROOT / 'tmp') as tmp:
    tmp = Path(tmp)
    entry = tmp / 'oracle.oak'
    entry.write_text(source)
    for backend in args.backends:
        if backend in ('native', 'bytecode'):
            cmd = [mg, '--no-hints'] + (['-b'] if backend == 'bytecode' else []) + [str(entry)]
        else:
            suffix, option = {'js': ('js', '--web'), 'go': ('go', '--go'), 'c': ('c', '--c')}[backend]
            generated = tmp / ('oracle.' + suffix)
            subprocess.run([mg, '--no-hints', 'build', option, '--entry', str(entry), '--output', str(generated)], cwd=ROOT, check=True, capture_output=True, text=True)
            if backend == 'js':
                cmd = ['node', str(generated)]
            elif backend == 'go':
                exe = tmp / 'oracle-go'
                subprocess.run(['go', 'build', '-o', str(exe), str(generated)], cwd=ROOT, check=True, capture_output=True, text=True)
                cmd = [str(exe)]
            else:
                exe = tmp / 'oracle-c'
                subprocess.run(['gcc', '-O0', str(generated), '-lm', '-o', str(exe)], cwd=ROOT, check=True, capture_output=True, text=True)
                cmd = [str(exe)]
        run = subprocess.run(cmd, cwd=ROOT, check=True, capture_output=True, text=True)
        result = ast.literal_eval(run.stdout)
        if result != expected:
            for i, (got, want) in enumerate(zip(result, expected)):
                if got != want:
                    raise AssertionError(f'{backend} sample {i} {samples[i].hex()}: {got!r} != {want!r}')
            raise AssertionError(f'{backend}: wrong result count')
        print(f'{backend}: {len(samples)} UTF-8 vectors matched', flush=True)
