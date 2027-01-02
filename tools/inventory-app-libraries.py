#!/usr/bin/env python3
"""Inventory Oak libraries for the staged app-core compatibility review.

This records files, not import behavior, backend support, or completed
integrations. It does not follow symlinked files or directories.
"""
import argparse
import hashlib
import json
import os
from pathlib import Path
import sys

DEFAULT_LIB = Path(__file__).resolve().parent.parent / 'lib'


def inventory(root):
    if root.is_symlink():
        raise ValueError('library root must not be a symlink')
    root = root.resolve(strict=True)
    if not root.is_dir():
        raise ValueError('library root must be a directory')
    entries = []

    def fail_walk(error):
        raise error

    for base, dirs, files in os.walk(root, followlinks=False, onerror=fail_walk):
        base = Path(base)
        # A partial inventory is more misleading than an explicit error.
        for name in dirs + files:
            if (base / name).is_symlink():
                raise ValueError(f'symlink in library tree: {base / name}')
        for name in files:
            path = base / name
            if path.suffix != '.oak':
                continue
            relative = path.relative_to(root).as_posix()
            data = path.read_bytes()
            entries.append({'module': relative[:-4], 'path': 'lib/' + relative,
                            'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest(),
                            'app_core_review': 'unassessed'})
    entries.sort(key=lambda entry: entry['path'])
    return {'schema': 1, 'meaning': 'file inventory only; no integration or support is implied',
            'library_count': len(entries), 'source_bytes': sum(e['bytes'] for e in entries),
            'libraries': entries}


def apply_reviews(report, review_file):
    """Overlay explicit, source-pinned reviews; never infer integration."""
    data = json.loads(review_file.read_text(encoding='utf-8'))
    if not isinstance(data, dict) or data.get('schema') != 1 or not isinstance(data.get('reviews'), list):
        raise ValueError('invalid review manifest')
    modules = {entry['module']: entry for entry in report['libraries']}
    seen = set()
    for review in data['reviews']:
        if not isinstance(review, dict) or set(review) != {'module', 'sha256', 'status', 'note'}:
            raise ValueError('invalid review entry')
        module, status, note = review['module'], review['status'], review['note']
        if not isinstance(module, str) or module not in modules or module in seen:
            raise ValueError(f'unknown or duplicate reviewed module: {module!r}')
        if status not in ('partial', 'pending', 'independent') or not isinstance(note, str) or not note.strip():
            raise ValueError(f'invalid review status or note for {module}')
        if not isinstance(review['sha256'], str) or len(review['sha256']) != 64 or any(
                c not in '0123456789abcdef' for c in review['sha256']):
            raise ValueError(f'invalid review hash for {module}')
        seen.add(module)
        entry = modules[module]
        if entry['sha256'] != review['sha256']:
            entry['app_core_review'] = 'stale'
        else:
            entry['app_core_review'] = status
        entry['review_note'] = note
        entry['reviewed_sha256'] = review['sha256']
    counts = {}
    for entry in report['libraries']:
        status = entry['app_core_review']
        counts[status] = counts.get(status, 0) + 1
    report['review_counts'] = dict(sorted(counts.items()))
    report['meaning'] = ('file inventory and manually recorded review notes; '
                         'partial does not mean complete integration or backend support')
    return report


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--lib-root', type=Path, default=DEFAULT_LIB)
    p.add_argument('--reviews', type=Path, help='optional source-pinned manual review manifest')
    p.add_argument('--output', type=Path, help='write JSON report; default stdout')
    args = p.parse_args()
    try:
        result = inventory(args.lib_root)
        if args.reviews:
            apply_reviews(result, args.reviews)
        report = json.dumps(result, indent=2) + '\n'
        if args.output:
            args.output.write_text(report, encoding='utf-8')
        else:
            print(report, end='')
    except (OSError, ValueError) as exc:
        print(f'inventory failed: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
