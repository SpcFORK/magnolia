#!/usr/bin/env python3
"""Compare fresh-process macro/library startup in two Magnolia executables.

Usage: python3 tools/bench-tokenizer-macro-startup.py BEFORE AFTER
The temporary matrix snapshot is a diagnostic, not a retained migration.
"""
import argparse
import importlib.util
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location('macro_compare', ROOT / 'tools/bench-macro-def-compare.py')
helper = importlib.util.module_from_spec(spec)
spec.loader.exec_module(helper)

OLD = 'fn matScale(mat, scalar) mat |> map(fn(row) row |> map(fn(x) x * scalar))'
NEW = ('fn matScale(mat, scalar) mat |> map(fn(row) if type(row) = :list '
       '{ true -> comprehend(:array, x, row, true, x * scalar), '
       '_ -> row |> map(fn(x) x * scalar) })')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('before', type=Path)
    parser.add_argument('after', type=Path)
    parser.add_argument('--samples', type=int, default=9)
    args = parser.parse_args()
    if args.samples < 1:
        parser.error('--samples must be positive')
    binaries = {'before': args.before.resolve(), 'after': args.after.resolve()}
    source = (ROOT / 'lib/ai-linalg.oak').read_text()
    if source.count(OLD) != 1:
        raise SystemExit('matScale call site differs from the expected baseline')
    with tempfile.TemporaryDirectory(prefix='token-macro-') as td:
        directory = Path(td)
        snapshots = {}
        for name, binary in binaries.items():
            path = directory / name
            candidate = source.replace(OLD, NEW) + f"\nfn macroBenchmarkMarker() '{name}-snapshot'\n"
            helper.make_snapshot(binary.read_bytes(), 'ai-linalg', candidate, path)
            snapshots[name] = path
        probe = directory / 'probe.oak'
        probe.write_text("print(import('ai-linalg').macroBenchmarkMarker())\n")
        for name, binary in snapshots.items():
            output, _ = helper.run(binary, '-n', probe)
            if output != f'{name}-snapshot':
                raise SystemExit(f'{name}: snapshot override not loaded')
        for mode in ('-n', '-b'):
            for name, binary in snapshots.items():
                output, _ = helper.run(binary, mode, ROOT / 'test/ai-matscale-macro-parity.integration.oak')
                if output != 'ai-matscale-parity-ok':
                    raise SystemExit(f'{mode} {name}: matrix parity failed: {output!r}')
        cases = [
            ('actual libraries', binaries, 'tools/bench-macro-def-startup.oak', '[2, true]'),
            ('matrix macro trial', snapshots, 'tools/bench-matscale-macro-startup.oak', '[[3]]'),
            ('matrix unchanged', binaries, 'tools/bench-matscale-macro-startup.oak', '[[3]]'),
        ]
        for mode in ('-n', '-b'):
            for label, executables, entry, expected in cases:
                values = {name: [] for name in binaries}
                for i in range(args.samples):
                    order = ('before', 'after') if i % 2 == 0 else ('after', 'before')
                    for name in order:
                        output, elapsed = helper.run(executables[name], mode, ROOT / entry)
                        if output != expected:
                            raise SystemExit(f'{mode} {label} {name}: unexpected output {output!r}')
                        values[name].append(elapsed)
                for name in binaries:
                    print(f'{mode} {label} {name}: {helper.summary(values[name])}', flush=True)


if __name__ == '__main__':
    main()
