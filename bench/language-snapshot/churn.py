#!/usr/bin/env python3
"""Probe peak RSS under short-lived list churn on tree, bytecode and C.

Uses the checked-in Linux wait4 helper. Each measured process computes an
independent arithmetic oracle; memory is peak whole-process RSS, not live heap.
"""
import argparse
import json
import os
import signal
from pathlib import Path
import statistics
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True)
p.add_argument('--samples', type=int, default=3)
p.add_argument('--output', type=Path)
a = p.parse_args()
if a.samples < 1: p.error('samples must be positive')
mg = str(a.magnolia.resolve())
env = dict(os.environ, GOMAXPROCS='1', GOTOOLCHAIN='local')
(ROOT / 'tmp').mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix='churn-', dir=ROOT / 'tmp') as d:
    d = Path(d)
    helper, generated, compiled = d / 'measure', d / 'churn.c', d / 'churn'
    def build(cmd):
        subprocess.run(cmd, cwd=ROOT, env=env, check=True, capture_output=True, timeout=300)
    build(['gcc', '-O2', str(HERE / 'testdata' / 'measure.c'), '-o', str(helper)])
    build([mg, '--no-hints', 'build', '--c', '--entry', str(HERE / 'churn.oak'), '--output', str(generated)])
    if 'mg_list_new(2)' not in generated.read_text():
        raise RuntimeError('expected the generated program to allocate a list; inspect the benchmark')
    build(['gcc', '-O2', str(generated), '-lm', '-o', str(compiled)])
    modes = {'tree': lambda n: [mg, '--no-hints', '-n', str(HERE / 'churn.oak'), str(n)],
             'bytecode': lambda n: [mg, '--no-hints', '-b', str(HERE / 'churn.oak'), str(n)],
             'generated-c': lambda n: [str(compiled), 'dummy', str(n)]}
    report = {'description': 'fresh-process peak RSS: short-lived list churn', 'samples': a.samples, 'results': {}}
    for n in (100000, 500000):
        expected = (n // 97) * sum(range(97)) + sum(range(n % 97))
        rows = {name: [] for name in modes}
        for i in range(a.samples):
            order = list(modes) if i % 2 == 0 else list(reversed(modes))
            for name in order:
                metrics = d / 'metrics.json'
                proc = subprocess.Popen([str(helper), str(metrics), *modes[name](n)], cwd=ROOT, env=env,
                                        stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
                                        start_new_session=True)
                try:
                    out, err = proc.communicate(timeout=120)
                except subprocess.TimeoutExpired:
                    os.killpg(proc.pid, signal.SIGKILL)
                    proc.communicate()
                    raise TimeoutError(f'{name} timed out')
                if proc.returncode:
                    raise RuntimeError(f'{name} exited {proc.returncode}: {err}')
                if out != str(expected) + '\n':
                    raise AssertionError(f'{name} returned {out!r}; expected {expected}')
                rows[name].append(json.loads(metrics.read_text()))
        report['results'][str(n)] = {'checksum': expected, 'variants': rows}
        for name, samples in rows.items():
            rss = [x['peak_rss_kib'] for x in samples]
            times = [x['wall_ms'] for x in samples]
            print(f'{n} {name}: peak RSS {statistics.median(rss):.0f} KiB '
                  f'({min(rss)}–{max(rss)}); wall {statistics.median(times):.2f} ms')
    if a.output:
        a.output.parent.mkdir(parents=True, exist_ok=True)
        a.output.write_text(json.dumps(report, indent=2) + '\n')
