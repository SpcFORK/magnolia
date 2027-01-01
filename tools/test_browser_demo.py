"""Tests for building the sample site without a long-lived HTTP server."""
import functools
import http.server
import importlib.util
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import urllib.request
import unittest

ROOT = Path(__file__).resolve().parent.parent
RUNNER = ROOT / 'tools' / 'browser-demo.py'


class BrowserDemoTests(unittest.TestCase):
    def setUp(self):
        (ROOT / 'tmp').mkdir(exist_ok=True)
        self.tmp = tempfile.TemporaryDirectory(dir=ROOT / 'tmp')
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.site = self.root / 'site'
        self.compiler = self.root / 'magnolia-fake'
        self.compiler.write_text('''#!/usr/bin/env python3
import os, pathlib, sys
if os.environ.get('FAKE_FAIL'):
    raise SystemExit(2)
if os.environ.get('FAKE_NO_OUTPUT'):
    raise SystemExit(0)
assert '--web' in sys.argv and '--esm' in sys.argv
entry = sys.argv[sys.argv.index('--entry') + 1]
assert entry in ('samples/browser-web-lib.oak', 'samples/browser-voxel-web-lib.oak')
out = pathlib.Path(sys.argv[sys.argv.index('--output') + 1])
out.write_text('generated library' if entry == 'samples/browser-web-lib.oak' else 'voxel library')
''')
        self.compiler.chmod(0o755)

    def run_demo(self, *args, env=None):
        return subprocess.run([sys.executable, str(RUNNER), *map(str, args)], cwd=ROOT,
                              text=True, capture_output=True, env=env)

    def test_prepare_builds_bundle_and_copies_sample(self):
        self.site.mkdir()
        (self.site / 'browser-web-lib.mjs').write_text('stale')
        result = self.run_demo('--magnolia', self.compiler, '--site', self.site, '--prepare-only')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.site / 'browser-web-lib.mjs').read_text(), 'generated library')
        for name in ('index.html', 'browser-demo.js'):
            self.assertEqual((self.site / name).read_bytes(), (ROOT / 'samples' / 'text-browser' / name).read_bytes())

    def test_compiler_outside_repository_is_rejected(self):
        with tempfile.TemporaryDirectory() as directory:
            external = Path(directory) / 'magnolia'
            external.write_text('not a compiler')
            result = self.run_demo('--magnolia', external, '--site', self.site, '--prepare-only')
            self.assertNotEqual(result.returncode, 0)
            self.assertIn('within the repository root', result.stderr)

    def test_voxel_adapter_is_explicitly_selected(self):
        result = self.run_demo('--magnolia', self.compiler, '--site', self.site, '--prepare-only', '--voxel')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.site / 'browser-web-lib.mjs').read_text(), 'voxel library')

    def test_failed_build_is_reported(self):
        env = dict(os.environ, FAKE_FAIL='1')
        result = self.run_demo('--magnolia', self.compiler, '--site', self.site, '--prepare-only', env=env)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Could not build Magnolia browser library', result.stderr)
        self.assertFalse((self.site / 'index.html').exists())

    def test_success_without_a_bundle_is_an_error(self):
        env = dict(os.environ, FAKE_NO_OUTPUT='1')
        result = self.run_demo('--magnolia', self.compiler, '--site', self.site, '--prepare-only', env=env)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('compiler produced no browser library', result.stderr)
        self.assertFalse((self.site / 'browser-web-lib.mjs').exists())
        self.assertEqual(list(self.site.glob('.browser-web-*.mjs')), [])

    def test_module_cors_and_stale_cache_headers(self):
        spec = importlib.util.spec_from_file_location('browser_demo_runner', RUNNER)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        self.site.mkdir()
        (self.site / 'index.html').write_text('updated')
        (self.site / 'browser-demo.js').write_text('export {};')
        handler = functools.partial(module.SampleHandler, directory=str(self.site))
        with http.server.ThreadingHTTPServer(('127.0.0.1', 0), handler) as server:
            thread = threading.Thread(target=server.serve_forever, daemon=True)
            thread.start()
            try:
                base = f'http://127.0.0.1:{server.server_port}'
                for path in ('/', '/browser-demo.js?module=1'):
                    req = urllib.request.Request(base + path, headers={
                        'Origin': 'null', 'If-Modified-Since': 'Wed, 31 Dec 2099 23:59:59 GMT'})
                    with urllib.request.urlopen(req) as response:
                        self.assertEqual(response.status, 200)
                        self.assertEqual(response.headers.get('Cache-Control'), 'no-store')
                        self.assertEqual(response.headers.get('Access-Control-Allow-Origin'), '*' if path.startswith('/browser-demo') else None)
            finally:
                server.shutdown()
                thread.join()

    def test_rejects_sample_source_as_output(self):
        result = self.run_demo('--magnolia', self.compiler, '--site', ROOT / 'samples' / 'text-browser', '--prepare-only')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('must differ', result.stderr)


if __name__ == '__main__':
    unittest.main()
