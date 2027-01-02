import importlib.util
import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('audit_hints', (Path(__file__).resolve().parents[2] / 'tools/audit-hints.py'))
audit = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audit)


class AuditHintsTests(unittest.TestCase):
    def test_discovery_recursive_and_sorted(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / 'lib' / 'nested').mkdir(parents=True)
            (root / 'lib' / 'z.oak').write_text('z')
            (root / 'lib' / 'nested' / 'a.oak').write_text('a')
            (root / 'lib' / 'ignored.txt').write_text('x')
            self.assertEqual(audit.discover(root, ['lib']), ['lib/nested/a.oak', 'lib/z.oak'])

    def test_retry_selects_failed_and_truncated_entries(self):
        with tempfile.TemporaryDirectory() as tmp:
            report = Path(tmp) / 'report.jsonl'
            rows = [
                {'file': 'lib/a.oak', 'status': 'ok', 'truncated': False},
                {'file': 'lib/b.oak', 'status': 'timeout', 'truncated': False},
                {'file': 'lib/c.oak', 'status': 'ok', 'truncated': True},
                {'file': 'lib/d.oak', 'status': 'error', 'truncated': False},
            ]
            report.write_text(''.join(json.dumps(row) + '\n' for row in rows))
            self.assertEqual(audit.retry_files(report, [row['file'] for row in rows]),
                             ['lib/b.oak', 'lib/c.oak', 'lib/d.oak'])
            rows[1]['file'] = '../outside.oak'
            report.write_text(''.join(json.dumps(row) + '\n' for row in rows))
            with self.assertRaisesRegex(ValueError, 'unknown file'):
                audit.retry_files(report, ['lib/a.oak'])
            report.write_text('{invalid json}\n')
            with self.assertRaisesRegex(ValueError, 'invalid retry report'):
                audit.retry_files(report, ['lib/a.oak'])

    def test_report_and_timeout_are_distinct(self):
        root = Path('/example')
        completed = subprocess.CompletedProcess([], 0, stdout=b'finding\n')
        with patch.object(audit.subprocess, 'run', return_value=completed) as run:
            result = audit.run_file(Path('/cli'), root, 'lib/a.oak', 1)
        self.assertEqual((result['status'], result['output']), ('ok', 'finding\n'))
        self.assertEqual(run.call_args.args[0], [str(Path('/cli')), 'hints', str(root / 'lib/a.oak')])
        self.assertNotEqual(run.call_args.kwargs['cwd'], str(root))
        with patch.object(audit.subprocess, 'run', side_effect=subprocess.TimeoutExpired('cli', 1, output=b'partial')):
            result = audit.run_file(Path('/cli'), root, 'lib/a.oak', 1)
        self.assertEqual((result['status'], result['output']), ('timeout', 'partial'))

    def test_output_cap_is_reported(self):
        completed = subprocess.CompletedProcess([], 0, stdout=b'x' * (audit.MAX_OUTPUT + 1))
        with patch.object(audit.subprocess, 'run', return_value=completed):
            result = audit.run_file(Path('/cli'), Path('/repo'), 'lib/a.oak', 1)
        self.assertTrue(result['truncated'])
        self.assertEqual(len(result['output']), audit.MAX_OUTPUT)


if __name__ == '__main__':
    unittest.main()
