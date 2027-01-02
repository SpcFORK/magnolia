#!/usr/bin/env python3
"""Measure per-process C object-literal churn before/after; check each checksum."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import signal
import statistics
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / 'bench/language-snapshot/object-churn.oak'
HELPER = ROOT / 'bench/language-snapshot/testdata/measure.c'
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('before', type=Path)
p.add_argument('after', type=Path)
p.add_argument('--samples', type=int, default=5)
p.add_argument('--iterations', type=int, nargs='+', default=[100000, 300000])
p.add_argument('--output', type=Path)
a = p.parse_args()
if a.samples < 1: p.error('samples must be positive')
if any(n < 1 for n in a.iterations): p.error('iterations must be positive')
clis = [a.before.resolve(), a.after.resolve()]
env = dict(os.environ, GOMAXPROCS='1')
report = {'description': 'C object-literal churn, dynamic and static keys; objects remain allocated',
          'samples': a.samples, 'sha256': [hashlib.sha256(x.read_bytes()).hexdigest() for x in clis],
          'results': {}}
with tempfile.TemporaryDirectory(prefix='c-object-bench-') as td:
    d = Path(td)
    helper = d / 'measure'
    def build(cmd):
        subprocess.run(cmd, cwd=ROOT, env=env, check=True, capture_output=True, timeout=180)
    build(['gcc', '-O2', str(HELPER), '-o', str(helper)])
    binaries = []
    for i, cli in enumerate(clis):
        generated, binary = d / f'{i}.c', d / str(i)
        build([str(cli), '--no-hints', 'build', '--c', '--entry', str(SOURCE), '--output', str(generated)])
        text = generated.read_text()
        if '= mg_obj_lit(' not in text or '= mg_obj_litk(' not in text:
            raise RuntimeError('expected both object literal construction paths')
        build(['gcc', '-O2', str(generated), '-lm', '-o', str(binary)])
        binaries.append(binary)
    for mode in ('dynamic', 'static'):
        report['results'][mode] = {}
        for n in a.iterations:
            rows = [[], []]
            for i in range(a.samples):
                for k in ([0, 1] if i % 2 == 0 else [1, 0]):
                    meta = d / 'measure.json'
                    proc = subprocess.Popen([str(helper), str(meta), str(binaries[k]), 'dummy', str(n), mode], cwd=ROOT,
                                            env=env, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
                                            start_new_session=True)
                    try:
                        out, err = proc.communicate(timeout=120)
                    except subprocess.TimeoutExpired:
                        os.killpg(proc.pid, signal.SIGKILL)
                        proc.communicate()
                        raise TimeoutError(f'{mode} {k} timed out')
                    if proc.returncode or out != str(7 * n) + '\n':
                        raise RuntimeError(f'{mode} {k}: exit {proc.returncode}, stdout={out!r}, stderr={err!r}')
                    rows[k].append(json.loads(meta.read_text()))
            report['results'][mode][str(n)] = {'checksum': 7 * n, 'before': rows[0], 'after': rows[1]}
            for label, values in zip(('before', 'after'), rows):
                rss = [v['peak_rss_kib'] for v in values]
                wall = [v['wall_ms'] for v in values]
                print(f'{mode} {n} {label}: RSS {statistics.median(rss):.0f} KiB ({min(rss)}–{max(rss)}), '
                      f'wall {statistics.median(wall):.2f} ms ({min(wall):.2f}–{max(wall):.2f})', flush=True)
if a.output:
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2) + '\n')
