"""Regression tests for cross-language benchmark result verification."""
import contextlib
import io
from pathlib import Path
import tempfile
import unittest
from unittest import mock

import run_bench


class MatrixVerificationTests(unittest.TestCase):
    def run_matrix(self, side_effect):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'results.csv'
            stdout = io.StringIO()
            with mock.patch('sys.argv', ['run_bench.py', '--runs', '3', '--filter', 'fib', '--output', str(output)]), \
                 mock.patch.object(run_bench, 'GOOSE', str(Path(directory) / 'missing')), \
                 mock.patch.object(run_bench, 'build_all'), \
                 mock.patch.object(run_bench, 'run_variant', side_effect=side_effect), \
                 contextlib.redirect_stdout(stdout):
                status = run_bench.main()
            return status, output.read_text(), stdout.getvalue()

    def test_intermediate_mismatch_cannot_pass(self):
        count = 0

        def intermittent(kind, workload):
            nonlocal count
            count += 1
            return ('fib=0' if count == 2 else 'fib=503283'), 0.01

        status, csv, text = self.run_matrix(intermittent)
        self.assertEqual(status, 1)
        self.assertIn('False', csv)
        self.assertIn('MISMATCH', text)
        self.assertIn('fib=0', text)

    def test_all_agreeing_wrong_is_not_a_pass(self):
        status, csv, text = self.run_matrix(lambda kind, workload: ('fib=1', 0.01))
        self.assertEqual(status, 1)
        self.assertIn('False', csv)
        self.assertIn('fib=503283', text)

    def test_every_repetition_correct(self):
        status, csv, text = self.run_matrix(lambda kind, workload: ('fib=503283', 0.01))
        self.assertEqual(status, 0)
        self.assertIn('True', csv)
        self.assertNotIn('MISMATCH', text)

    def test_failed_backend_does_not_write_pass(self):
        def broken(kind, workload):
            raise RuntimeError('process failed')
        with self.assertRaisesRegex(RuntimeError, 'process failed'):
            self.run_matrix(broken)

    def test_filtered_output_and_positive_runs_required(self):
        for args in (['--filter', 'fib'], ['--runs', '0'], ['--filter', 'missing', '--output', 'unused']):
            with self.subTest(args=args), \
                 mock.patch('sys.argv', ['run_bench.py', *args]), \
                 mock.patch.object(run_bench, 'build_all') as build, \
                 contextlib.redirect_stderr(io.StringIO()), \
                 self.assertRaises(SystemExit):
                run_bench.main()
            build.assert_not_called()


if __name__ == '__main__':
    unittest.main()
