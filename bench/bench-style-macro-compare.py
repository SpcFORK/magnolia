#!/usr/bin/env python3
"""Compare the actual style-bake filter against a temporary macro variant."""
import argparse
import re
import statistics
import struct
import subprocess
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OLD = "parts := split(raw, ' ') |> filter(fn(p) trim(p) != '')"
NEW = "parts := comprehend(:array, p, split(raw, ' '), trim(p) != '', p)"
MAGIC = b'mgsnap\x01\x00\x00\x00'


def pack_bytes(data):
    return b'\xdb' + struct.pack('>I', len(data)) + data


def snapshot(binary, source, destination):
    entry = b'\x81' + pack_bytes(b'lib/style-bake.oak') + pack_bytes(source)
    destination.write_bytes(binary + entry + f'{len(entry):24d}'.encode() + MAGIC)
    destination.chmod(0o755)


def run(binary, mode, entry):
    started = time.perf_counter()
    result = subprocess.run(
        [str(binary), '--no-hints', mode, str(entry)], cwd=ROOT,
        capture_output=True, text=True, check=True, timeout=120,
    )
    return result.stdout, (time.perf_counter() - started) * 1000


def summary(values):
    return f'{statistics.median(values):.1f} ms ({min(values):.1f}–{max(values):.1f})'


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('cli', type=Path, help='current Magnolia executable')
    parser.add_argument('--samples', type=int, default=5)
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    executable = args.cli.resolve().read_bytes()
    original = (ROOT / 'lib/style-bake.oak').read_text()
    if original.count(OLD) != 1:
        raise SystemExit('style-bake call site differs from the expected baseline')
    probe = "\nfn macroSnapshotProbe() 'snapshot-ok'\n"

    with tempfile.TemporaryDirectory(prefix='magnolia-style-macro-') as directory:
        directory = Path(directory)
        bins = {}
        for name, source in [('base', original), ('candidate', original.replace(OLD, NEW))]:
            bins[name] = directory / name
            snapshot(executable, (source + probe).encode(), bins[name])
        probe_file = directory / 'probe.oak'
        probe_file.write_text("print(import('style-bake').macroSnapshotProbe())\n")
        for name, binary in bins.items():
            output, _ = run(binary, '-n', probe_file)
            if output != 'snapshot-ok':
                raise SystemExit(f'{name}: snapshot override did not load')

        for mode in ('-n', '-b'):
            oracle, _ = run(bins['base'], mode, ROOT / 'test/style-macro-parity.integration.oak')
            actual, _ = run(bins['candidate'], mode, ROOT / 'test/style-macro-parity.integration.oak')
            if actual != oracle:
                raise SystemExit(f'{mode}: call-site parity mismatch')
            cold = {name: [] for name in bins}
            hot = {name: [] for name in bins}
            for i in range(args.samples):
                order = ('base', 'candidate') if i % 2 == 0 else ('candidate', 'base')
                for name in order:
                    _, elapsed = run(bins[name], mode, ROOT / 'bench/bench-style-macro-startup.oak')
                    cold[name].append(elapsed)
                    output, _ = run(bins[name], mode, ROOT / 'bench/bench-style-macro.oak')
                    match = re.fullmatch(r'style ms=([0-9.]+) checksum=600\s*', output)
                    if not match:
                        raise SystemExit(f'{mode} {name}: incorrect benchmark output {output!r}')
                    hot[name].append(float(match.group(1)))
            for name in bins:
                print(f'{mode} {name}: startup {summary(cold[name])}; '
                      f'1,200 calls {summary(hot[name])}')


if __name__ == '__main__':
    main()
