#!/usr/bin/env python3
"""Compare checked library churn across fresh native, bytecode, JS, Go and C processes.

Linux wait4 peak RSS, GCC -O2. Build time excluded; wall time includes startup.
These synthetic fixtures do not establish general language or application speed.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import signal
import statistics
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parent.parent
HERE = ROOT / 'bench/language-snapshot'
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('before', type=Path)
p.add_argument('after', type=Path)
p.add_argument('--samples', type=int, default=5)
p.add_argument('--modes', nargs='+', choices=['tree', 'bytecode', 'js', 'go', 'c'],
               default=['tree', 'bytecode', 'js', 'c'])
p.add_argument('--cases', nargs='+', choices=['scope', 'event', 'event-miss', 'batch', 'hot-atom', 'hot-string'],
               default=['scope', 'event', 'batch'])
p.add_argument('--miss-iterations', type=int, nargs='+', default=[10000, 50000])
p.add_argument('--hot-iterations', type=int, nargs='+', default=[10000])
p.add_argument('--batch-iterations', type=int, nargs='+', default=[100])
p.add_argument('--scope-iterations', type=int, nargs='+', default=[100, 1000])
p.add_argument('--event-iterations', type=int, nargs='+', default=[1000, 10000])
p.add_argument('--output', type=Path)
a = p.parse_args()
if platform.system() != 'Linux': p.error('Linux wait4 RSS units required')
if a.samples < 1 or any(n < 1 for n in a.scope_iterations + a.event_iterations + a.batch_iterations + a.hot_iterations + a.miss_iterations):
    p.error('samples and iterations must be positive')
clis = [a.before.resolve(), a.after.resolve()]
env = dict(os.environ, GOMAXPROCS='1', GOTOOLCHAIN='local')
cases = [('scope', HERE / 'scope-release-churn.oak', a.scope_iterations),
         ('event', HERE / 'event-unsubscribe-churn.oak', a.event_iterations),
         ('event-miss', HERE / 'event-miss.oak', a.miss_iterations),
         ('batch', HERE / 'scope-dispose-batch.oak', a.batch_iterations),
         ('hot-atom', HERE / 'event-hot.oak', a.hot_iterations),
         ('hot-string', HERE / 'event-hot.oak', a.hot_iterations)]
cases = [case for case in cases if case[0] in a.cases]
report = {'description': __doc__, 'platform': platform.platform(), 'samples': a.samples,
          'sha256': [hashlib.sha256(x.read_bytes()).hexdigest() for x in clis],
          'environment': {'GOMAXPROCS': '1', 'GOTOOLCHAIN': 'local'}, 'modes': a.modes, 'results': {}}

def build(cmd):
    subprocess.run(cmd, cwd=ROOT, env=env, capture_output=True, check=True, timeout=180)

with tempfile.TemporaryDirectory(prefix='magnolia-library-deletion-') as td:
    d = Path(td)
    helper = d / 'measure'
    build(['gcc', '-O2', str(HERE / 'testdata/measure.c'), '-o', str(helper)])
    binaries = {}
    for case, source, _ in cases:
        for i, cli in enumerate(clis):
            js, c, executable = d / f'{case}-{i}.js', d / f'{case}-{i}.c', d / f'{case}-{i}-c'
            go_source, go_executable = d / f'{case}-{i}.go', d / f'{case}-{i}-go'
            if 'js' in a.modes:
                build([str(cli), '--no-hints', 'build', '--web', '--entry', str(source), '--output', str(js)])
            if 'go' in a.modes:
                build([str(cli), '--no-hints', 'build', '--go', '--entry', str(source), '--output', str(go_source)])
                build(['go', 'build', '-o', str(go_executable), str(go_source)])
            if 'c' in a.modes:
                build([str(cli), '--no-hints', 'build', '--c', '--entry', str(source), '--output', str(c)])
                build(['gcc', '-O2', str(c), '-lm', '-o', str(executable)])
            binaries[case, i] = (js, go_executable, executable)
    def measure(command, expected):
        meta = d / 'measure.json'
        proc = subprocess.Popen([str(helper), str(meta), *map(str, command)], cwd=ROOT, env=env,
                                stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, start_new_session=True)
        try:
            out, err = proc.communicate(timeout=120)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            proc.communicate()
            raise TimeoutError(f'timed out: {command}')
        if proc.returncode or out != expected:
            raise RuntimeError(f'{command}: exit {proc.returncode}, stdout={out!r}, stderr={err!r}')
        return json.loads(meta.read_text())
    for case, source, sizes in cases:
        report['results'][case] = {}
        for n in sizes:
            report['results'][case][str(n)] = {}
            expected = (f'[{n}, 0, 0]\n' if case == 'scope' else
                        f'[0, {n}, 0]\n' if case == 'event' else
                        f'[{128 * n}, 0]\n' if case == 'batch' else
                        f'[{n}, 0]\n' if case == 'event-miss' else f'[{n}, {n}]\n')
            for mode in a.modes:
                def command(i):
                    extra = [case.removeprefix('hot-')] if case.startswith('hot-') else []
                    if mode in ('tree', 'bytecode'):
                        return [clis[i], '--no-hints', '-n' if mode == 'tree' else '-b', source, n, *extra]
                    js, go_executable, executable = binaries[case, i]
                    if mode == 'js':
                        return ['node', js, n, *extra]
                    return [go_executable if mode == 'go' else executable, 'dummy', n, *extra]
                rows = [[], []]
                # Warm file-system caches; this does not warm the next process's JIT.
                for i in (0, 1): measure(command(i), expected)
                for sample in range(a.samples):
                    for i in ((0, 1) if sample % 2 == 0 else (1, 0)):
                        rows[i].append(measure(command(i), expected))
                report['results'][case][str(n)][mode] = {'expected': expected.rstrip(),
                                                        'before': rows[0], 'after': rows[1]}
                for label, values in zip(('before', 'after'), rows):
                    wall = [v['wall_ms'] for v in values]
                    rss = [v['peak_rss_kib'] for v in values]
                    print(f'{case} {n} {mode} {label}: '
                          f'wall {statistics.median(wall):.2f} ms ({min(wall):.2f}–{max(wall):.2f}); '
                          f'RSS {statistics.median(rss):.0f} KiB ({min(rss)}–{max(rss)})', flush=True)
if a.output:
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2) + '\n')
