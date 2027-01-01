#!/usr/bin/env python3
"""Alternate fresh-process macro/library runs against a Git source baseline.

Example: python3 tools/bench-macro-def-compare.py tmp/macro-doc-cli --baseline-ref HEAD^
Snapshots override only the selected module in the supplied executable. This
is a focused diagnostic, not an end-to-end build benchmark.
"""
import argparse
import re
import statistics
import struct
import subprocess
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MAGIC = b'mgsnap\x01\x00\x00\x00'


def pack(data):
    return b'\xdb' + struct.pack('>I', len(data)) + data


def make_snapshot(executable, module, source, out):
    entry = b'\x81' + pack(f'lib/{module}.oak'.encode()) + pack(source.encode())
    out.write_bytes(executable + entry + f'{len(entry):24d}'.encode() + MAGIC)
    out.chmod(0o755)


def run(binary, mode, source):
    start = time.perf_counter()
    out = subprocess.run([str(binary), '--no-hints', mode, str(source)], cwd=ROOT,
                         text=True, capture_output=True, check=True, timeout=120).stdout
    return out.strip(), (time.perf_counter() - start) * 1000


def summary(v):
    return f'{statistics.median(v):.1f} ms ({min(v):.1f}–{max(v):.1f})'


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('cli', type=Path)
    parser.add_argument('--baseline-ref', required=True, help='Git ref containing the baseline module')
    parser.add_argument('--module', choices=('build-imports', 'gui-color'), default='build-imports')
    parser.add_argument('--samples', type=int, default=5)
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    old = subprocess.check_output(['git', 'show', f'{args.baseline_ref}:lib/{args.module}.oak'], cwd=ROOT, text=True)
    current = (ROOT / 'lib' / f'{args.module}.oak').read_text()
    executable = args.cli.resolve().read_bytes()
    (ROOT / 'tmp').mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='macro-def-', dir=ROOT / 'tmp') as td:
        directory = Path(td)
        bins = {}
        for name, source in [('baseline', old), ('candidate', current)]:
            binary = directory / name
            make_snapshot(executable, args.module, source + f"\nfn macroBenchmarkMarker() '{name}-snapshot'\n", binary)
            bins[name] = binary
        probe = directory / 'probe.oak'
        probe.write_text(f"print(import('{args.module}').macroBenchmarkMarker())\n")
        for name, binary in bins.items():
            if run(binary, '-n', probe)[0] != f'{name}-snapshot':
                raise SystemExit(f'{name}: snapshot override not loaded')
        cases = [
            ('cold real libraries', ROOT / 'tools/bench-macro-def-startup.oak', r'\[2, true\]', False),
            ('real library calls', ROOT / 'tools/bench-macro-def-library.oak', r'library ms=([0-9.]+) checksum=765700', True),
            ('user expansion', ROOT / 'tools/bench-user-macro-expansion.oak', r'user macro expansion ms=([0-9.]+) checksum=595', True),
        ]
        for mode in ('-n', '-b'):
            for label, path, pattern, internal in cases:
                values = {name: [] for name in bins}
                for i in range(args.samples):
                    order = ('baseline', 'candidate') if i % 2 == 0 else ('candidate', 'baseline')
                    for name in order:
                        output, elapsed = run(bins[name], mode, path)
                        match = re.fullmatch(pattern, output)
                        if not match:
                            raise SystemExit(f'{mode} {label} {name}: unexpected output {output!r}')
                        values[name].append(float(match.group(1)) if internal else elapsed)
                for name in bins:
                    print(f'{mode} {label} {name}: {summary(values[name])}', flush=True)


if __name__ == '__main__':
    main()
