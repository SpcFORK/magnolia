"""App-core library inventory is deterministic and reports facts only."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

TOOL = (Path(__file__).resolve().parents[2] / 'tools/inventory-app-libraries.py')


class LibraryInventoryTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.lib = self.root / 'lib'
        (self.lib / 'nested').mkdir(parents=True)
        (self.lib / 'z.oak').write_bytes(b'hi\n')
        (self.lib / 'nested' / 'a.oak').write_bytes(b'hello')
        (self.lib / 'ignore.txt').write_text('not an Oak module')
        self.report = self.root / 'report.json'

    def run_tool(self, *extra):
        return subprocess.run([sys.executable, str(TOOL), '--lib-root', str(self.lib),
                               '--output', str(self.report), *map(str, extra)],
                              capture_output=True, text=True)

    def test_manual_reviews_and_stale_source(self):
        import hashlib
        digest = hashlib.sha256((self.lib / 'z.oak').read_bytes()).hexdigest()
        reviews = self.root / 'reviews.json'
        review = {'module': 'z', 'sha256': digest, 'status': 'partial', 'note': 'adapter only'}
        reviews.write_text(json.dumps({'schema': 1, 'reviews': [review]}))
        result = self.run_tool('--reviews', reviews)
        self.assertEqual(result.returncode, 0, result.stderr)
        data = json.loads(self.report.read_text())
        self.assertEqual(data['review_counts'], {'partial': 1, 'unassessed': 1})
        self.assertEqual(data['libraries'][1]['review_note'], 'adapter only')
        (self.lib / 'z.oak').write_text('changed')
        result = self.run_tool('--reviews', reviews)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(json.loads(self.report.read_text())['review_counts'],
                         {'stale': 1, 'unassessed': 1})
        self.report.unlink()
        reviews.write_text(json.dumps({'schema': 1, 'reviews': [review, review]}))
        result = self.run_tool('--reviews', reviews)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('duplicate', result.stderr)
        self.assertFalse(self.report.exists())

    def test_unknown_review_rejected(self):
        reviews = self.root / 'reviews.json'
        reviews.write_text(json.dumps({'schema': 1, 'reviews': [
            {'module': 'missing', 'sha256': '0' * 64, 'status': 'pending', 'note': 'todo'}]}))
        result = self.run_tool('--reviews', reviews)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('unknown', result.stderr)

    def test_repository_review_manifest_is_current(self):
        reviews = TOOL.with_name('app-core-integration-reviews.json')
        result = subprocess.run([sys.executable, str(TOOL), '--reviews', str(reviews),
                                 '--output', str(self.report)], capture_output=True, text=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        counts = json.loads(self.report.read_text())['review_counts']
        self.assertGreater(counts.get('partial', 0), 0)
        self.assertEqual(counts.get('stale', 0), 0, 'refresh reviews after library changes')

    def test_deterministic_complete_file_list(self):
        run = self.run_tool()
        self.assertEqual(run.returncode, 0, run.stderr)
        text = self.report.read_text()
        data = json.loads(text)
        self.assertEqual((data['library_count'], data['source_bytes']), (2, 8))
        self.assertEqual([e['module'] for e in data['libraries']], ['nested/a', 'z'])
        self.assertTrue(all(e['app_core_review'] == 'unassessed' and len(e['sha256']) == 64
                            for e in data['libraries']))
        self.assertEqual(self.run_tool().returncode, 0)
        self.assertEqual(self.report.read_text(), text)

    @unittest.skipUnless(hasattr(os, 'symlink'), 'symlinks unavailable')
    def test_symlink_rejected_not_silently_omitted(self):
        try:
            (self.lib / 'link.oak').symlink_to(self.lib / 'z.oak')
        except OSError as exc:
            self.skipTest(f'symlinks unavailable: {exc}')
        run = self.run_tool()
        self.assertNotEqual(run.returncode, 0)
        self.assertIn('symlink', run.stderr)
        self.assertFalse(self.report.exists())


if __name__ == '__main__':
    unittest.main()
