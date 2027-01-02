#!/usr/bin/env python3
"""Measure one checked integer recurrence across available local runtimes.

Linux only: per-child peak RSS comes from wait4 (KiB). Artifacts are created in
an ephemeral directory; report JSON is opt-in. AOT compilation is excluded
from execution times and is recorded separately. Not a language-wide ranking.
"""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import platform
import shutil
import signal
import statistics
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--magnolia', type=Path, required=True, help='built binary with embedded libraries')
p.add_argument('--samples', type=int, default=5)
p.add_argument('--iterations', type=int, nargs='+', default=[10000, 100000])
p.add_argument('--output', type=Path)
a = p.parse_args()
if not hasattr(os, 'wait4') or platform.system() != 'Linux':
    p.error('Linux with wait4 is required for comparable RSS units')
if a.samples < 1 or any(n < 1 or n > 10000000 for n in a.iterations):
    p.error('samples must be positive; iterations must be in 1..10000000')
mg = str(a.magnolia.resolve())
if not Path(mg).is_file():
    p.error('Magnolia binary not found')
env = dict(os.environ, GOMAXPROCS='1', GOTOOLCHAIN='local')
def version(command):
    try:
        r = subprocess.run(command, cwd=ROOT, env=env, capture_output=True, text=True, timeout=10, check=True)
        return (r.stdout or r.stderr).splitlines()[0]
    except (OSError, subprocess.SubprocessError, IndexError):
        return 'unavailable'

def measured(cmd, outfile, timeout=60):
    # The small native wrapper forks the target and calls wait4. Forking the
    # benchmark directly from this Python process would count Python's resident
    # pages as part of the target's maximum RSS, even after exec.
    metadata = outfile.with_suffix('.metrics.json')
    with outfile.open('w+b') as out:
        proc = subprocess.Popen([str(helper), str(metadata), *cmd], cwd=ROOT, env=env,
                                stdout=out, stderr=subprocess.STDOUT, start_new_session=True)
        try:
            proc.wait(timeout=timeout)
        except subprocess.TimeoutExpired:
            os.killpg(proc.pid, signal.SIGKILL)
            proc.wait()
            raise TimeoutError(f'timed out: {cmd!r}')
        out.seek(0)
        data = out.read().decode('utf-8', errors='replace')
    if proc.returncode:
        raise RuntimeError(f'exit {proc.returncode}: {cmd!r}\n{data[:3000]}')
    return json.loads(metadata.read_text()), data

srcs = {ext: (HERE / 'testdata' if ext == 'c' else HERE) / ('recurrence.' + ext) for ext in ('oak', 'py', 'js', 'go', 'c', 'lua')}
report = {
    'schema': 1, 'description': 'Sequential bounded integer recurrence; cold fresh processes, cache warmup only',
    'platform': platform.platform(), 'machine': platform.machine(), 'samples': a.samples,
    'iterations': a.iterations, 'environment': {'GOMAXPROCS': '1', 'GOTOOLCHAIN': 'local'},
    'magnolia_sha256': hashlib.sha256(Path(mg).read_bytes()).hexdigest(),
    'versions': {'python': version(['python3', '--version']), 'node': version(['node', '--version']),
                 'gcc': version(['gcc', '--version']), 'go': version(['go', 'version']),
                 'lua': version(['lua', '-v']), 'luajit': version(['luajit', '-v'])},
    'source': {ext: {'bytes': len(path.read_bytes()), 'gzip_bytes': len(gzip.compress(path.read_bytes(), mtime=0))}
               for ext, path in srcs.items()}, 'builds': {}, 'artifacts': {}, 'results': {}, 'skipped': []}
(ROOT / 'tmp').mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix='language-snapshot-', dir=ROOT / 'tmp') as td:
    t = Path(td)
    log = t / 'log'
    helper = t / 'measure'
    if not shutil.which('gcc'):
        raise SystemExit('gcc is required to build the small RSS measurement helper')
    subprocess.run(['gcc', '-O2', str(HERE / 'testdata' / 'measure.c'), '-o', str(helper)],
                   cwd=ROOT, env=env, check=True, capture_output=True, timeout=60)
    modes = {'magnolia-tree': lambda n: [mg, '--no-hints', '-n', str(srcs['oak']), str(n)],
             'magnolia-bytecode': lambda n: [mg, '--no-hints', '-b', str(srcs['oak']), str(n)]}
    if shutil.which('python3'):
        modes['python-cpython'] = lambda n: ['python3', str(srcs['py']), str(n)]
    else: report['skipped'].append('python-cpython')
    if shutil.which('node'):
        modes['javascript-node'] = lambda n: ['node', str(srcs['js']), str(n)]
    else: report['skipped'].append('javascript-node')
    for command, name in [('lua', 'lua'), ('luajit', 'luajit')]:
        if shutil.which(command):
            modes[name] = lambda n, executable=command: [executable, str(srcs['lua']), str(n)]
        else:
            report['skipped'].append(name)
    def build(name, cmd, artifact):
        info, _ = measured(cmd, log, timeout=300)
        report['builds'][name] = info
        report['artifacts'][name] = {'bytes': artifact.stat().st_size}
    if shutil.which('gcc'):
        cexe = t / 'c-native'
        build('c-gcc', ['gcc', '-O2', str(srcs['c']), '-o', str(cexe)], cexe)
        modes['c-gcc'] = lambda n: [str(cexe), str(n)]
    else: report['skipped'].append('c-gcc')
    if shutil.which('go'):
        goexe = t / 'go-native'
        build('go-native', ['go', 'build', '-o', str(goexe), str(srcs['go'])], goexe)
        modes['go-native'] = lambda n: [str(goexe), str(n)]
    else: report['skipped'].append('go-native')
    for target, suffix, needed in [('web', 'js', 'node'), ('go', 'go', 'go'), ('c', 'c', 'gcc')]:
        label = 'magnolia-' + target
        if not shutil.which(needed):
            report['skipped'].append(label)
            continue
        generated = t / ('generated.' + suffix)
        build(label + '-emit', [mg, '--no-hints', 'build', '--' + target, '--entry', str(srcs['oak']), '--output', str(generated)], generated)
        if target == 'web':
            modes[label] = lambda n, path=generated: ['node', str(path), str(n)]
        else:
            executable = t / (target + '-generated')
            cmd = ['go', 'build', '-o', str(executable), str(generated)] if target == 'go' else ['gcc', '-O2', str(generated), '-lm', '-o', str(executable)]
            build(label + '-compile', cmd, executable)
            # Unlike Node and the interpreter CLI, AOT executables' args()[0]
            # is the program name: supply a dummy to put N at Oak index 2.
            modes[label] = lambda n, path=executable: [str(path), 'dummy', str(n)]
    report['artifacts']['magnolia-runtime'] = {'bytes': Path(mg).stat().st_size}
    for n in a.iterations:
        expected = 1
        for _ in range(n): expected = (expected * 17 + 23) % 104729
        names = list(modes)
        rows = {name: [] for name in names}
        # One fresh-process cache warmup per variant. JIT warmup is not carried
        # into the fresh measured processes.
        for name in names:
            _, out = measured(modes[name](n), log)
            if out != f'{expected}\n': raise AssertionError(f'{name} warmup: {out!r} != {expected}')
        for sample in range(a.samples):
            # Rotate and reverse execution order to limit systematic drift.
            order = names[sample % len(names):] + names[:sample % len(names)]
            if sample % 2: order.reverse()
            for name in order:
                info, out = measured(modes[name](n), log)
                if out != f'{expected}\n': raise AssertionError(f'{name}: {out!r} != {expected}')
                rows[name].append(info)
        report['results'][str(n)] = {'checksum': expected, 'variants': rows}
        print(f'iterations={n}, checksum={expected}')
        for name in names:
            times = [r['wall_ms'] for r in rows[name]]
            rss = [r['peak_rss_kib'] for r in rows[name]]
            print(f'  {name:20} wall {statistics.median(times):8.2f} ms '
                  f'({min(times):.2f}–{max(times):.2f}), peak RSS median {statistics.median(rss):.0f} KiB')
if a.output:
    a.output.parent.mkdir(parents=True, exist_ok=True)
    a.output.write_text(json.dumps(report, indent=2) + '\n')
    print(f'Wrote {a.output}')
