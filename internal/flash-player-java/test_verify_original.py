#!/usr/bin/env python3
"""Integrity guard tests, including proof that changed class bytes refuse."""
import hashlib
import json
import shutil
import tempfile
import unittest
import zipfile
from pathlib import Path
from verify_original import ROOT, verify, verify_manifest

MANIFEST = ROOT / 'original-manifest.json'

class OriginalIntegrity(unittest.TestCase):
    def test_unchanged_original(self):
        self.assertEqual(verify_manifest(ROOT / 'classes', MANIFEST), 20)

    def test_modified_class_is_detected(self):
        with tempfile.TemporaryDirectory() as d:
            out = Path(d) / 'classes'
            shutil.copytree(ROOT / 'classes', out)
            target = out / 'com/macromedia/flash/Flash.class'
            data = bytearray(target.read_bytes())
            data[-1] ^= 1
            target.write_bytes(data)
            with self.assertRaisesRegex(ValueError, 'working class differs'):
                verify_manifest(out, MANIFEST)

    def test_extra_class_is_detected(self):
        with tempfile.TemporaryDirectory() as d:
            out = Path(d) / 'classes'
            shutil.copytree(ROOT / 'classes', out)
            (out / 'unexpected.class').write_bytes(b'')
            with self.assertRaisesRegex(ValueError, 'class-file set'):
                verify_manifest(out, MANIFEST)

    def test_independent_synthetic_archive(self):
        with tempfile.TemporaryDirectory() as d:
            root = Path(d)
            classes = root / 'classes'
            target = classes / 'sample/Example.class'
            target.parent.mkdir(parents=True)
            target.write_bytes(b'example class')
            archive = root / 'sample.zip'
            with zipfile.ZipFile(archive, 'w') as z:
                z.writestr('sample/Example.class', target.read_bytes())
            manifest = root / 'manifest.json'
            manifest.write_text(json.dumps({
                'archive_sha256': hashlib.sha256(archive.read_bytes()).hexdigest(),
                'archive_classes': [{
                    'path': 'sample/Example.class', 'bytes': len(target.read_bytes()),
                    'sha256': hashlib.sha256(target.read_bytes()).hexdigest(),
                }],
            }))
            self.assertEqual(verify(archive, classes, manifest), 1)
            target.write_bytes(b'changed class')
            with self.assertRaisesRegex(ValueError, 'working class differs'):
                verify(archive, classes, manifest)

    def test_modified_archive_is_detected(self):
        with tempfile.TemporaryDirectory() as d:
            target = Path(d) / 'copy.zip'
            target.write_bytes(b'not the original archive')
            with self.assertRaisesRegex(ValueError, 'archive hash'):
                verify(target, ROOT / 'classes', MANIFEST)

if __name__ == '__main__':
    unittest.main()
