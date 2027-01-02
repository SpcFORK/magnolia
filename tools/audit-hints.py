#!/usr/bin/env python3
"""Run incremental, isolated Magnolia hints checks and write JSON Lines.

Each completed or timed-out file is flushed immediately, so an interrupted run
retains useful results. This reports findings, not semantic correctness.
"""
import argparse
from concurrent.futures import ThreadPoolExecutor, as_completed
import os
from pathlib import Path
import subprocess
import tempfile
import json
import sys

ROOT = Path(__file__).resolve().parent.parent
MAX_OUTPUT = 256 * 1024


def discover(root, roots):
    files = set()
    for name in roots:
        base = root / name
        if base.is_symlink() or not base.is_dir():
            raise ValueError(f'invalid source directory: {base}')
        for parent, dirs, names in os.walk(base, followlinks=False):
            parent = Path(parent)
            if any((parent / name).is_symlink() for name in dirs + names):
                raise ValueError(f'symlink in source tree: {parent}')
            for name in names:
                path = parent / name
                if path.suffix == '.oak':
                    files.add(path.relative_to(root).as_posix())
    return sorted(files)


def retry_files(report, discovered):
    """Select unfinished or truncated entries without trusting report paths."""
    allowed = set(discovered)
    selected = set()
    with report.open(encoding='utf-8') as source:
        for line_number, line in enumerate(source, 1):
            try:
                item = json.loads(line)
                name, status = item['file'], item['status']
                truncated = item['truncated']
            except (ValueError, KeyError, TypeError) as exc:
                raise ValueError(f'invalid retry report line {line_number}') from exc
            if not isinstance(name, str) or name not in allowed:
                raise ValueError(f'unknown file in retry report line {line_number}: {name!r}')
            if status not in ('ok', 'error', 'timeout') or not isinstance(truncated, bool):
                raise ValueError(f'invalid retry status in line {line_number}')
            if status != 'ok' or truncated:
                selected.add(name)
    return sorted(selected)


def run_file(cli, root, name, timeout):
    # Hints writes a ledger even in report mode; give each process a private
    # working directory so parallel audits do not race on that file.
    with tempfile.TemporaryDirectory(prefix='magnolia-hints-audit-') as cwd:
        try:
            result = subprocess.run([str(cli), 'hints', str(root / name)], cwd=cwd,
                                    stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
                                    timeout=timeout)
            output = result.stdout
            status = 'ok' if result.returncode == 0 else 'error'
            code = result.returncode
        except subprocess.TimeoutExpired as exc:
            output = exc.stdout or b''
            status, code = 'timeout', None
        except OSError as exc:
            output = str(exc).encode('utf-8', errors='replace')
            status, code = 'error', None
    return {'file': name, 'status': status, 'exit_code': code,
            'truncated': len(output) > MAX_OUTPUT,
            'output': output[:MAX_OUTPUT].decode('utf-8', errors='replace')}


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--cli', type=Path, required=True, help='built Magnolia executable')
    p.add_argument('--output', type=Path, required=True, help='JSONL progress report')
    p.add_argument('--roots', nargs='+', default=['lib', 'cmd', 'test', 'tools', 'samples'])
    p.add_argument('--jobs', type=int, default=2)
    p.add_argument('--timeout', type=float, default=30, help='seconds per file')
    p.add_argument('--retry-report', type=Path,
                   help='retry timed-out, failed or truncated entries from an earlier JSONL report')
    args = p.parse_args()
    if not 1 <= args.jobs <= 8 or not 0 < args.timeout <= 3600:
        p.error('jobs must be 1..8 and timeout must be in (0, 3600]')
    try:
        cli = args.cli.resolve(strict=True)
        files = discover(ROOT, args.roots)
        if args.retry_report:
            if args.retry_report.resolve() == args.output.resolve():
                raise ValueError('retry report and output must be different files')
            files = retry_files(args.retry_report, files)
        args.output.parent.mkdir(parents=True, exist_ok=True)
        counts = {'ok': 0, 'error': 0, 'timeout': 0}
        with args.output.open('w', encoding='utf-8') as report:
            with ThreadPoolExecutor(max_workers=args.jobs) as pool:
                jobs = [pool.submit(run_file, cli, ROOT, name, args.timeout) for name in files]
                for job in as_completed(jobs):
                    item = job.result()
                    counts[item['status']] += 1
                    report.write(json.dumps(item, ensure_ascii=True) + '\n')
                    report.flush()
                    done = sum(counts.values())
                    if done % 25 == 0 or done == len(files):
                        print(f'checked {done}/{len(files)}: {counts}', flush=True)
        return 1 if counts['error'] or counts['timeout'] else 0
    except (OSError, ValueError) as exc:
        print(f'audit failed: {exc}', file=sys.stderr)
        return 2


if __name__ == '__main__':
    sys.exit(main())
