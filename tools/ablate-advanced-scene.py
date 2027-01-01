#!/usr/bin/env python3
"""Run bounded, semantic ablations of the advanced app/GUI scene samples.

These checks compare deterministic output, not performance or display pixels.
They create temporary source variants and never modify the samples.
"""
import argparse
from pathlib import Path
import subprocess
import tempfile
import sys

ROOT = Path(__file__).resolve().parents[1]
BRIDGE = ROOT / 'samples' / 'advanced-scene-web-bridge.oak'
SCENE = ROOT / 'samples' / 'advanced-scene-headless.oak'


def replace_once(source, old, new):
    if source.count(old) != 1:
        raise ValueError(f'expected exactly one occurrence of {old!r}')
    return source.replace(old, new, 1)


def bridge_variant(source, mode):
    if mode == 'clear':
        source = replace_once(source, 'overlay := scene.frameOverlay()', 'overlay := scene.frame()')
    elif mode == 'no-shader':
        source = replace_once(source, 'image := gui.shaderDrawRaster(window, 0, 0, panel)',
                              'image := { type: :ok }')
    elif mode != 'baseline':
        raise ValueError(f'unknown bridge variant {mode!r}')
    return replace_once(
        source,
        "print(string([result.error, result.frames, len(frames), closed.type, scene.state()]) + '\\n')",
        "kinds := frames.0 |> std.map(fn(cmd) cmd.type)\n"
        "print(string([result.error, kinds, len(frames), scene.state()]) + '\\n')",
    )


def run(cli, source, mode, timeout):
    with tempfile.TemporaryDirectory(prefix='magnolia-scene-ablation-') as tmp:
        entry = Path(tmp) / 'sample.oak'
        entry.write_text(source, encoding='utf-8')
        result = subprocess.run([str(cli), '--no-hints', mode, str(entry)], cwd=ROOT,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                timeout=timeout, check=False)
        if result.returncode:
            raise RuntimeError(f'{mode} exited {result.returncode}:\n'
                               + result.stderr.decode('utf-8', errors='replace'))
        return result.stdout.decode('utf-8')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--magnolia', required=True, type=Path, help='built Magnolia executable')
    parser.add_argument('--timeout', type=float, default=90, help='per-run timeout in seconds')
    args = parser.parse_args()
    if args.timeout <= 0:
        parser.error('--timeout must be positive')
    try:
        cli = args.magnolia.resolve(strict=True)
        bridge = BRIDGE.read_text(encoding='utf-8')
        scene = SCENE.read_text(encoding='utf-8')
        uncapped = replace_once(scene, 'checked := validate({ stepUs: 10, maxSteps: 3 }, {',
                                'checked := validate({ stepUs: 10, maxSteps: 10 }, {')
        cases = [
            ('baseline bridge', bridge_variant(bridge, 'baseline'),
             '[?, [:frame_begin, :image_data, :text, :frame_end], 3, :disposed]\n'),
            ('clear instead of overlay', bridge_variant(bridge, 'clear'),
             "['unexpected bridge commands', [:frame_begin, :image_data, :rect, :text, :frame_end], 1, :disposed]\n"),
            ('no shader image', bridge_variant(bridge, 'no-shader'),
             "['unexpected bridge commands', [:frame_begin, :text, :frame_end], 1, :disposed]\n"),
            ('capped clock', scene, (ROOT / 'test/fixtures/advanced-scene-headless.expected').read_text(encoding='utf-8')),
            ('larger catch-up cap', uncapped, (ROOT / 'test/fixtures/advanced-scene-uncapped.expected').read_text(encoding='utf-8')),
        ]
        for mode in ('-n', '-b'):
            for name, source, expected in cases:
                got = run(cli, source, mode, args.timeout)
                if got != expected:
                    raise ValueError(f'{mode} {name}: output mismatch\nexpected: {expected}actual: {got}')
                print(f'PASS {mode} {name}', flush=True)
        print('These are headless semantic checks, not display, GPU, or performance measurements.')
        return 0
    except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as exc:
        print(f'ablation failed: {exc}', file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main())
