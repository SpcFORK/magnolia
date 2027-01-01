#!/usr/bin/env python3
"""Compare a temporary matScale comprehension against its real call site.

Build the current CLI, then run: python3 tools/bench-matscale-macro-compare.py
/path/to/magnolia. Neither the source module nor the CLI is modified.
"""
import argparse
import importlib.util
import re
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
OLD = 'fn matScale(mat, scalar) mat |> map(fn(row) row |> map(fn(x) x * scalar))'
NEW = ('fn matScale(mat, scalar) mat |> map(fn(row) if type(row) = :list '
       '{ true -> comprehend(:array, x, row, true, x * scalar), '
       '_ -> row |> map(fn(x) x * scalar) })')

spec = importlib.util.spec_from_file_location('macro_compare', ROOT / 'tools/bench-macro-def-compare.py')
helper = importlib.util.module_from_spec(spec)
spec.loader.exec_module(helper)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('cli', type=Path)
    parser.add_argument('--samples', type=int, default=5)
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    executable = args.cli.resolve().read_bytes()
    source = (ROOT / 'lib/ai-linalg.oak').read_text()
    if source.count(OLD) != 1:
        raise SystemExit('matScale call site differs from the expected baseline')

    with tempfile.TemporaryDirectory(prefix='matscale-macro-') as td:
        directory = Path(td)
        binaries = {}
        for name, text in [('baseline', source), ('candidate', source.replace(OLD, NEW))]:
            path = directory / name
            helper.make_snapshot(executable, 'ai-linalg', text + f"\nfn macroBenchmarkMarker() '{name}-snapshot'\n", path)
            binaries[name] = path
        probe = directory / 'probe.oak'
        probe.write_text("print(import('ai-linalg').macroBenchmarkMarker())\n")
        for name, binary in binaries.items():
            output, _ = helper.run(binary, '-n', probe)
            if output != f'{name}-snapshot':
                raise SystemExit(f'{name}: snapshot override not loaded')

        for mode in ('-n', '-b'):
            for name, binary in binaries.items():
                output, _ = helper.run(binary, mode, ROOT / 'test/ai-matscale-macro-parity.integration.oak')
                if output != 'ai-matscale-parity-ok':
                    raise SystemExit(f'{mode} {name}: parity failed: {output}')
            cold = {name: [] for name in binaries}
            small = {name: [] for name in binaries}
            large = {name: [] for name in binaries}
            for i in range(args.samples):
                order = ('baseline', 'candidate') if i % 2 == 0 else ('candidate', 'baseline')
                for name in order:
                    output, elapsed = helper.run(binaries[name], mode, ROOT / 'tools/bench-matscale-macro-startup.oak')
                    if output != '[[3]]':
                        raise SystemExit(f'{mode} {name}: unexpected cold output: {output}')
                    cold[name].append(elapsed)
                    output, _ = helper.run(binaries[name], mode, ROOT / 'tools/bench-matscale-macro.oak')
                    match = re.fullmatch(r'4 ms=([0-9.]+) checksum=300\n24 ms=([0-9.]+) checksum=60', output)
                    if not match:
                        raise SystemExit(f'{mode} {name}: unexpected timed output: {output}')
                    small[name].append(float(match.group(1)))
                    large[name].append(float(match.group(2)))
            for label, values in [('cold', cold), ('4x4', small), ('24x24', large)]:
                for name in binaries:
                    print(f'{mode} {label} {name}: {helper.summary(values[name])}', flush=True)


if __name__ == '__main__':
    main()
