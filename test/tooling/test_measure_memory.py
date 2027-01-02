"""Checks memory harness accounting, oracle and failure handling."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

TOOL = (Path(__file__).resolve().parents[2] / 'tools/measure-memory.py')


@unittest.skipUnless(sys.platform in ('linux', 'darwin') and hasattr(os, 'wait4'), 'wait4 required')
class MemoryHarnessTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.binary = self.root / 'fake magnolia'
        self.binary.write_text('''#!/usr/bin/env python3
import os, sys, time
from pathlib import Path
mode = os.environ.get('FAKE_RESULT', 'ok')
if mode == 'timeout': time.sleep(5)
if mode == 'exit': sys.exit(17)
fixture = Path(sys.argv[-2]).stem
n = int(sys.argv[-1])
if fixture == 'empty': output = 'empty\\n'
elif fixture == 'gui_import': output = 'gui=function\\n'
else:
    output = f'rows={n}:{n-1}:{2*(n-1)}'
    if fixture == 'class_methods': output += f':{3*(n-1)}'
    output += '\\n'
if mode == 'wrong': output = 'wrong\\n'
print(output, end='')
if mode != 'no-stat': print('MAGSTAT TotalAlloc=123 Mallocs=4 HeapAlloc=56', file=sys.stderr)
''')
        self.binary.chmod(0o755)
        self.report = self.root / 'report.json'

    def run_tool(self, *args, result='ok'):
        return subprocess.run([sys.executable, str(TOOL), str(self.binary), '--count', '3',
                               '--runs', '1', '--output', str(self.report), *args],
                              env=dict(os.environ, FAKE_RESULT=result),
                              text=True, capture_output=True, timeout=15)

    def test_all_oracles_and_modes(self):
        run = self.run_tool()
        self.assertEqual(run.returncode, 0, run.stderr)
        data = json.loads(self.report.read_text())
        self.assertEqual(len(data['samples']), 10)
        self.assertEqual(len(data['binary_sha256']), 64)
        for s in data['samples']:
            self.assertEqual((s['total_alloc_bytes'], s['mallocs'], s['heap_alloc_at_exit_bytes']), (123, 4, 56))
            self.assertGreater(s['peak_rss_bytes'], 0)

    def test_peak_does_not_inherit_python_launcher_high_water(self):
        import resource
        # Linux wait4 directly on a forked child can report the launcher's
        # high-water mark. The small supervisor forks again after exec.
        reserve = bytearray(128 * 1024 * 1024)
        reserve[0] = 1
        parent_peak = resource.getrusage(resource.RUSAGE_SELF).ru_maxrss
        if sys.platform == 'linux':
            parent_peak *= 1024
        run = self.run_tool('--scenarios', 'empty', '--modes', 'tree')
        self.assertEqual(run.returncode, 0, run.stderr)
        peak = json.loads(self.report.read_text())['samples'][0]['peak_rss_bytes']
        self.assertGreater(parent_peak, 100 * 1024 * 1024)
        self.assertLess(peak, parent_peak, 'measurement inherited Python RSS high-water mark')

    def test_failure_does_not_write_report(self):
        for result in ('exit', 'wrong', 'no-stat'):
            with self.subTest(result=result):
                run = self.run_tool('--scenarios', 'empty', '--modes', 'tree', result=result)
                self.assertNotEqual(run.returncode, 0, run.stderr)
                self.assertFalse(self.report.exists())

    def test_timeout_and_invalid_count(self):
        run = self.run_tool('--scenarios', 'empty', '--modes', 'tree', '--timeout', '0.1', result='timeout')
        self.assertNotEqual(run.returncode, 0)
        self.assertIn('timed out', run.stderr)
        self.assertFalse(self.report.exists())
        run = self.run_tool('--count', '0')
        self.assertNotEqual(run.returncode, 0)
        self.assertFalse(self.report.exists())


if __name__ == '__main__':
    unittest.main()
