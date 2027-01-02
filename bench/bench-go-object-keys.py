#!/usr/bin/env python3
"""Compare generated-Go integer object keys: startup, workload and warm set/delete.

Linux process metrics come from wait4; Go benchmark B/op and allocs/op are
runtime allocation measurements. Workload process wall time includes startup;
code generation and compilation are excluded. Checksums are verified.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import platform
import re
import shutil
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
p.add_argument('--iterations', type=int, nargs='+', default=[100000, 1000000])
p.add_argument('--benchtime', default='150ms')
p.add_argument('--output', type=Path)
a = p.parse_args()
if platform.system() != 'Linux': p.error('Linux wait4 RSS units required')
if a.samples < 1 or any(n < 1 or n > 10000000 for n in a.iterations):
    p.error('samples must be positive and iterations must be within 1..10000000')
# Bound argument length before the regular expression and before passing it
# to Go; absurd durations are not useful benchmark settings.
if not re.fullmatch(r'[1-9][0-9]{0,8}(?:ms|s)', a.benchtime):
    p.error('benchtime must be 1 to 9 digits followed by ms or s')
clis = [a.before.resolve(), a.after.resolve()]
env = dict(os.environ, GOMAXPROCS='1', GOTOOLCHAIN='local', GOWORK='off')
go_version = subprocess.run(['go', 'version'], env=env, capture_output=True, text=True, check=True, timeout=20).stdout.strip()
report = {'description': __doc__, 'platform': platform.platform(), 'go_version': go_version,
          'samples': a.samples, 'benchtime': a.benchtime,
          'sha256': [hashlib.sha256(x.read_bytes()).hexdigest() for x in clis],
          'environment': {'GOMAXPROCS': '1', 'GOTOOLCHAIN': 'local', 'GOWORK': 'off'},
          'artifacts': {}, 'startup': {}, 'workload': {}, 'microbench': {}}

def checked(command, cwd=ROOT, timeout=180, custom_env=env):
    return subprocess.run([str(v) for v in command], cwd=cwd, env=custom_env,
                          capture_output=True, text=True, check=True, timeout=timeout)

def summary(name, rows):
    for label, values in zip(('before', 'after'), rows):
        wall = [v['wall_ms'] for v in values]
        rss = [v['peak_rss_kib'] for v in values]
        print(f'{name} {label}: wall {statistics.median(wall):.2f} ms '
              f'({min(wall):.2f}–{max(wall):.2f}); RSS {statistics.median(rss):.0f} KiB '
              f'({min(rss)}–{max(rss)})', flush=True)

with tempfile.TemporaryDirectory(prefix='magnolia-go-object-keys-') as td:
    root = Path(td)
    helper = root / 'measure'
    checked(['gcc', '-O2', HERE / 'testdata/measure.c', '-o', helper])
    binaries = []
    for i, cli in enumerate(clis):
        d = root / str(i)
        d.mkdir()
        generated, startup_source = d / 'main.go', d / 'startup.go'
        executable, startup, test = d / 'workload', d / 'startup', d / 'micro.test'
        checked([cli, '--no-hints', 'build', '--go', '--entry', HERE / 'go-object-delete.oak', '--output', generated])
        checked([cli, '--no-hints', 'build', '--go', '--entry', HERE / 'go-key-startup.oak', '--output', startup_source])
        checked(['go', 'build', '-o', executable, generated])
        checked(['go', 'build', '-o', startup, startup_source])
        benchfile = d / 'main_test.go'
        shutil.copyfile(ROOT / 'test/go/testdata/go_object_key_test.go', benchfile)
        checked(['go', 'test', '-c', '-o', test, generated, benchfile])
        report['artifacts'][str(i)] = {'workload_source_bytes': generated.stat().st_size,
                                        'workload_executable_bytes': executable.stat().st_size,
                                        'startup_source_bytes': startup_source.stat().st_size,
                                        'startup_executable_bytes': startup.stat().st_size}
        binaries.append((executable, startup, test))
    def measure(command, expected):
        meta = root / 'measure.json'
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
    def pairs(command, expected):
        for i in (0, 1): measure(command(i), expected)
        rows = [[], []]
        for sample in range(a.samples):
            for i in ((0, 1) if sample % 2 == 0 else (1, 0)):
                rows[i].append(measure(command(i), expected))
        return rows
    startup_rows = pairs(lambda i: [binaries[i][1]], 'ok\n')
    report['startup'] = {'before': startup_rows[0], 'after': startup_rows[1]}
    summary('startup (no int object keys)', startup_rows)
    # One diagnostic observation, not a statistical startup measurement.
    traces = []
    for _, startup, _ in binaries:
        proc = checked([startup], custom_env=dict(env, GODEBUG='inittrace=1'))
        if proc.stdout != 'ok\n': raise RuntimeError('unexpected startup output')
        lines = [line for line in proc.stderr.splitlines() if line.startswith('init main ')]
        traces.append(lines[-1] if lines else None)
    report['main_inittrace_one_observation'] = traces
    for mode in ('small', 'large'):
        report['workload'][mode] = {}
        for n in a.iterations:
            expected = f'[{n * (n - 1) // 2}, 0]\n'
            rows = pairs(lambda i: [binaries[i][0], 'dummy', n, mode], expected)
            report['workload'][mode][str(n)] = {'expected': expected.rstrip(), 'before': rows[0], 'after': rows[1]}
            summary(f'workload {mode} {n}', rows)
    pattern = re.compile(r'^(BenchmarkSetDelete\w+)\s+(\d+)\s+([0-9.]+)\s+ns/op\s+(\d+)\s+B/op\s+(\d+)\s+allocs/op\s*$')
    rows = [[], []]
    for sample in range(a.samples):
        for i in ((0, 1) if sample % 2 == 0 else (1, 0)):
            out = checked([binaries[i][2], '-test.run=^$', '-test.bench=^BenchmarkSetDelete',
                           '-test.benchmem', '-test.benchtime=' + a.benchtime, '-test.count=1']).stdout
            found = {}
            for line in out.splitlines():
                m = pattern.match(line)
                if m:
                    found[m[1]] = {'iterations': int(m[2]), 'ns_per_op': float(m[3]),
                                   'bytes_per_op': int(m[4]), 'allocs_per_op': int(m[5])}
            if len(found) != 5: raise RuntimeError(f'expected five microbenchmarks, got: {out}')
            rows[i].append(found)
    report['microbench'] = {'before': rows[0], 'after': rows[1]}
    for name in sorted(rows[0][0]):
        for label, values in zip(('before', 'after'), rows):
            ns = [v[name]['ns_per_op'] for v in values]
            sizes = sorted(set((v[name]['bytes_per_op'], v[name]['allocs_per_op']) for v in values))
            print(f'{name} {label}: {statistics.median(ns):.2f} ns/op '
                  f'({min(ns):.2f}–{max(ns):.2f}); B/op and allocs/op {sizes}', flush=True)
if a.output:
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2) + '\n')
