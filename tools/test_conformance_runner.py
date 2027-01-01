#!/usr/bin/env python3
"""Regression tests for the shell conformance driver's failure accounting."""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

SOURCE = Path(__file__).resolve().parent / 'conformance.sh'


class ConformanceRunnerTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        (self.root / 'tools').mkdir()
        self.cases = self.root / 'test/conformance'
        self.cases.mkdir(parents=True)
        shutil.copyfile(SOURCE, self.root / 'tools/conformance.sh')
        (self.cases / 'KNOWN').write_text('')
        self.cli = self.root / 'fake-magnolia'
        self.cli.write_text('''#!/usr/bin/env python3
import os, sys
from pathlib import Path
if 'build' in sys.argv:
    print('specific builder diagnostic', file=sys.stderr)
    sys.exit(int(os.environ.get('FAKE_BUILD_FAIL', '17')))
name = Path(sys.argv[-1]).stem
output = os.environ.get('FAKE_OUTPUT', 'expected-' + name + '\\n')
sys.stdout.write(output)
if name == os.environ.get('FAKE_FAIL'):
    sys.exit(7)
''')
        self.cli.chmod(0o755)
        # Exercise the JS build path even on machines without Node.
        (self.root / 'node').write_text("#!/bin/sh\nprintf 'expected-good\\n'\n")
        (self.root / 'node').chmod(0o755)
        for name in ('good', 'bad'):
            (self.cases / (name + '.oak')).write_text('// test\n')
            (self.cases / (name + '.expected')).write_text('expected-' + name + '\n')

    def run_driver(self, *args, fail='', output=None, build_fail='17'):
        env = dict(os.environ, FAKE_FAIL=fail, FAKE_BUILD_FAIL=build_fail)
        env['PATH'] = str(self.root) + os.pathsep + env.get('PATH', '')
        if output is not None:
            env['FAKE_OUTPUT'] = output
        else:
            env.pop('FAKE_OUTPUT', None)
        return subprocess.run(['bash', str(self.root / 'tools/conformance.sh'),
                               '-m', str(self.cli), *args],
                              cwd=self.root, env=env, text=True, capture_output=True)

    def test_success(self):
        result = self.run_driver('-b', 'native bytecode', 'good')
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn('2 passed, 0 failed', result.stdout)

    def test_matching_output_with_nonzero_exit_is_failure_even_if_known(self):
        (self.cases / 'KNOWN').write_text('bad native expected divergence\n')
        (self.cases / 'bad.native.expected').write_text('different\n')
        result = self.run_driver('-b', 'native', 'bad', fail='bad')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('FAIL  native', result.stdout)
        self.assertIn('exit 7', result.stdout)
        self.assertNotIn('KNOWN native', result.stdout)

    def test_known_must_match_exact_alternative_and_successful_exit(self):
        (self.cases / 'KNOWN').write_text('bad native documented divergence\n')
        (self.cases / 'bad.native.expected').write_text('known\n')
        result = self.run_driver('-b', 'native', 'bad', output='known\n')
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn('KNOWN native', result.stdout)
        for output, fail in [('unrelated\n', ''), ('known', ''), ('known\n', 'bad')]:
            with self.subTest(output=output, fail=fail):
                result = self.run_driver('-b', 'native', 'bad', output=output, fail=fail)
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('FAIL  native', result.stdout)
        # A fixed backend is a pass against the main oracle, not a known failure.
        result = self.run_driver('-b', 'native', 'bad')
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn('ok    native', result.stdout)
        self.assertNotIn('KNOWN native', result.stdout)

    def test_missing_known_oracle_rejected_before_run(self):
        (self.cases / 'KNOWN').write_text('good native divergence\n')
        result = self.run_driver('-b', 'native', 'good')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('missing known-divergence expectation', result.stderr)

    def test_failed_builder_reports_diagnostics_and_exit(self):
        result = self.run_driver('-b', 'js', 'good')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('FAIL  js', result.stdout)
        self.assertIn('exit 17', result.stdout)
        self.assertIn('specific builder diagnostic', result.stdout)

    def test_successful_builder_chatter_does_not_pollute_output(self):
        result = self.run_driver('-b', 'js', 'good', build_fail='0')
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn('ok    js', result.stdout)
        self.assertNotIn('specific builder diagnostic', result.stdout + result.stderr)

    def test_exact_output_includes_trailing_newlines(self):
        for output in ('expected-good', 'expected-good\n\n'):
            with self.subTest(output=output):
                result = self.run_driver('-b', 'native', 'good', output=output)
                self.assertNotEqual(result.returncode, 0, result.stdout + result.stderr)
                self.assertIn('FAIL  native', result.stdout)

    def test_failed_record_does_not_replace_any_oracle(self):
        for name in ('good', 'bad'):
            (self.cases / (name + '.expected')).write_text('old-' + name + '\n')
        result = self.run_driver('--record', 'good', 'bad', fail='bad')
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('record failed: bad', result.stderr)
        for name in ('good', 'bad'):
            self.assertEqual((self.cases / (name + '.expected')).read_text(), 'old-' + name + '\n')

    def test_successful_record_updates_oracle(self):
        (self.cases / 'good.expected').write_text('old\n')
        result = self.run_driver('--record', 'good')
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((self.cases / 'good.expected').read_text(), 'expected-good\n')

    def test_rejects_unknown_backend_or_missing_case_or_expectation(self):
        for args in [('-b', 'unknown', 'good'), ('-b', 'native', 'missing')]:
            with self.subTest(args=args):
                self.assertNotEqual(self.run_driver(*args).returncode, 0)
        (self.cases / 'good.expected').unlink()
        self.assertNotEqual(self.run_driver('-b', 'native', 'good').returncode, 0)


if __name__ == '__main__':
    unittest.main()
