#!/usr/bin/env python3
"""Measure whole-process peak RSS and Go allocation counters for Oak fixtures.

Linux/macOS only: wait4 supplies per-child peak RSS. Each sample is a fresh
process; this does not measure retained heap or GPU/browser/child-process RAM.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import threading
import time

ROOT = Path(__file__).resolve().parent.parent
FIXTURES = ROOT / 'tools' / 'memory-fixtures'


def fixture_path(name: str) -> Path:
    if name not in SCENARIOS:
        raise ValueError(f'unknown scenario {name!r}')
    if not re.fullmatch(r'[A-Za-z0-9_]+', name):
        raise ValueError(f'invalid fixture name {name!r}')
    base = FIXTURES.resolve(strict=True)
    candidate = (base / (name + '.oak')).resolve(strict=True)
    try:
        candidate.relative_to(base)
    except ValueError as exc:
        raise ValueError(f'invalid fixture path for scenario {name!r}') from exc
    return candidate
SCENARIOS = ('empty', 'objects', 'classes', 'class_methods', 'gui_import')
STAT = re.compile(rb'MAGSTAT TotalAlloc=(\d+) Mallocs=(\d+) HeapAlloc=(\d+)')


def oracle(scenario, n):
    if scenario == 'empty':
        return b'empty\n'
    if scenario == 'gui_import':
        return b'gui=function\n'
    base = f'rows={n}:{n - 1}:{2 * (n - 1)}'
    if scenario == 'class_methods':
        base += f':{3 * (n - 1)}'
    return (base + '\n').encode()


def sample(supervisor, binary, scenario, mode, n, timeout):
    args = [str(binary), '--no-hints']
    if mode == 'bytecode':
        args.append('-b')
    args.extend([str(FIXTURES / (scenario + '.oak')), str(n)])
    env = os.environ.copy()
    env.update(MAGSTAT='1', GOMAXPROCS='1')
    env.pop('MAGALLOC', None)  # pprof changes GC/allocation behavior
    with tempfile.TemporaryFile() as out, tempfile.TemporaryFile() as err, tempfile.TemporaryFile() as rss:
        started = time.monotonic()
        process = subprocess.Popen([str(supervisor), str(rss.fileno()), *args], cwd=ROOT, env=env,
                                   stdout=out, stderr=err, pass_fds=(rss.fileno(),),
                                   start_new_session=True)
        expired = threading.Event()

        def kill_timed_out():
            expired.set()
            try:
                os.killpg(process.pid, signal.SIGKILL)
            except ProcessLookupError:
                pass

        timer = threading.Timer(timeout, kill_timed_out)
        timer.daemon = True
        timer.start()
        try:
            process.wait()
        finally:
            timer.cancel()
            timer.join()
        elapsed = time.monotonic() - started
        out.seek(0)
        err.seek(0)
        stdout = out.read(65537)
        stderr = err.read(262145)
        rss.seek(0)
        raw_rss = rss.read(100)
    if expired.is_set():
        raise RuntimeError(f'{scenario}/{mode} timed out after {timeout}s')
    if process.returncode != 0:
        raise RuntimeError(f'{scenario}/{mode} exit {process.returncode}: {stderr[-2000:]!r}')
    if stdout != oracle(scenario, n):
        raise RuntimeError(f'{scenario}/{mode} output mismatch: {stdout[:2000]!r}')
    matches = STAT.findall(stderr)
    if len(matches) != 1 or len(stderr) > 262144:
        raise RuntimeError(f'{scenario}/{mode} missing or ambiguous MAGSTAT: {stderr[-2000:]!r}')
    allocated, mallocs, heap = map(int, matches[0])
    try:
        peak = int(raw_rss)
        if peak <= 0:
            raise ValueError('non-positive RSS')
    except ValueError as exc:
        raise RuntimeError(f'{scenario}/{mode} invalid RSS report: {raw_rss!r}') from exc
    # wait4 returns bytes on macOS and KiB on Linux.
    peak_bytes = peak if sys.platform == 'darwin' else peak * 1024
    return {'scenario': scenario, 'mode': mode, 'count': n,
            'peak_rss_bytes': peak_bytes, 'total_alloc_bytes': allocated,
            'mallocs': mallocs, 'heap_alloc_at_exit_bytes': heap,
            'wall_seconds': elapsed}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('binary', type=Path, help='previously built Magnolia executable')
    p.add_argument('--count', type=int, default=10000, help='rows per class/object case')
    p.add_argument('--runs', type=int, default=3, help='fresh processes per case/mode')
    p.add_argument('--timeout', type=float, default=120, help='seconds per process')
    p.add_argument('--scenarios', nargs='+', choices=SCENARIOS, default=list(SCENARIOS))
    p.add_argument('--modes', nargs='+', choices=('tree', 'bytecode'), default=['tree', 'bytecode'])
    p.add_argument('--output', type=Path, help='write JSON here after all samples succeed (default stdout)')
    args = p.parse_args()
    if sys.platform not in ('linux', 'darwin') or not hasattr(os, 'wait4'):
        p.error('per-process RSS measurement requires Linux or macOS with wait4')
    if not 1 <= args.count <= 1000000 or not 1 <= args.runs <= 100 or not 0 < args.timeout <= 3600:
        p.error('count must be 1..1000000, runs 1..100, timeout > 0 and <= 3600 seconds')
    try:
        binary = args.binary.resolve(strict=True)
        if not binary.is_file() or not os.access(binary, os.X_OK):
            raise ValueError('binary must be an executable file')
        h = hashlib.sha256()
        with binary.open('rb') as f:
            for block in iter(lambda: f.read(1024 * 1024), b''):
                h.update(block)
        cc_name = os.environ.get('CC', 'cc')
        allowed_compilers = {'cc', 'clang', 'gcc'}
        if cc_name not in allowed_compilers:
            raise ValueError(f'CC must be one of {sorted(allowed_compilers)}')
        cc = shutil.which(cc_name)
        if not cc:
            raise RuntimeError('a C compiler is required for the small RSS supervisor (set CC)')
        results = []
        with tempfile.TemporaryDirectory(prefix='magnolia-memory-') as tmp:
            supervisor = Path(tmp) / 'memory-wait'
            build = subprocess.run([cc, '-O2', '-std=c11', '-o', str(supervisor),
                                    str(ROOT / 'tools' / 'memory-wait.c')],
                                   stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=60)
            if build.returncode:
                raise RuntimeError(f'RSS supervisor build failed: {build.stderr[-2000:]!r}')
            for scenario in args.scenarios:
                for mode in args.modes:
                    for _ in range(args.runs):
                        results.append(sample(supervisor, binary, scenario, mode, args.count, args.timeout))
        report = {'binary_sha256': h.hexdigest(), 'binary_bytes': binary.stat().st_size,
                  'platform': sys.platform, 'gomaxprocs': '1',
                  'go_environment': {k: os.environ.get(k) for k in ('GOGC', 'GOMEMLIMIT', 'GODEBUG')},
                  'fixture_sha256': {name: hashlib.sha256(fixture_path(name).read_bytes()).hexdigest()
                                     for name in args.scenarios},
                  'samples': results}
        payload = json.dumps(report, indent=2) + '\n'
        if args.output:
            args.output.write_text(payload, encoding='utf-8')
        else:
            print(payload, end='')
    except (OSError, ValueError, RuntimeError, subprocess.TimeoutExpired) as exc:
        print(f'memory measurement failed: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
