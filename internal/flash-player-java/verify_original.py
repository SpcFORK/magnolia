#!/usr/bin/env python3
"""Verify that the editable project's Flash 2 base is byte-identical to its ZIP.

Run from any directory. This is an integrity check, not a Flash player.
"""
import argparse
import hashlib
import json
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent

def digest(data):
    return hashlib.sha256(data).hexdigest()

def verify_manifest(classes, manifest):
    """Check the tracked class files against the tracked size/hash manifest.

    This detects accidental changes; it does not prove the manifest itself is
    authentic. Pass an original archive to verify() for an independent check.
    """
    record = json.loads(manifest.read_text(encoding='utf-8'))
    expected = {item['path']: item for item in record['archive_classes']}
    if len(expected) != len(record['archive_classes']):
        raise ValueError('duplicate manifest path')
    for name in expected:
        path = Path(name)
        if path.is_absolute() or '..' in path.parts:
            raise ValueError('unsafe member path')
    actual = {p.relative_to(classes).as_posix() for p in classes.rglob('*') if p.is_file()}
    if actual != set(expected):
        raise ValueError('working class-file set differs from manifest')
    for name, item in expected.items():
        raw = (classes / name).read_bytes()
        if len(raw) != item['bytes'] or digest(raw) != item['sha256']:
            raise ValueError('working class differs from manifest: ' + name)
    return len(expected)


def verify(archive, classes, manifest):
    record = json.loads(manifest.read_text(encoding='utf-8'))
    if digest(archive.read_bytes()) != record['archive_sha256']:
        raise ValueError('archive hash mismatch')
    verify_manifest(classes, manifest)
    expected = {item['path']: item for item in record['archive_classes']}
    with zipfile.ZipFile(archive) as z:
        names = z.namelist()
        if len(names) != len(set(names)) or set(names) != set(expected):
            raise ValueError('archive member set differs from manifest')
        for name, item in expected.items():
            raw = z.read(name)
            if len(raw) != item['bytes'] or digest(raw) != item['sha256']:
                raise ValueError('archive member mismatch: ' + name)
            if (classes / name).read_bytes() != raw:
                raise ValueError('working class differs from archived original: ' + name)
    return len(expected)

def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--archive', type=Path, help='optional original ZIP for independent comparison')
    p.add_argument('--classes', type=Path, default=ROOT / 'classes')
    p.add_argument('--manifest', type=Path, default=ROOT / 'original-manifest.json')
    args = p.parse_args()
    if args.archive:
        print('PASS:', verify(args.archive, args.classes, args.manifest), 'class files match the archive')
    else:
        print('PASS:', verify_manifest(args.classes, args.manifest), 'class files match the tracked manifest')

if __name__ == '__main__':
    main()
