"""Benchmark tools pass paths as arguments, not shell commands."""
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest import mock

import run_bench
import run_m5


class CommandSafetyTests(unittest.TestCase):
    def test_literal_metacharacters_in_real_subprocess(self):
        with tempfile.TemporaryDirectory() as directory:
            marker = Path(directory) / 'injected'
            value = f'quoted path"; touch {marker}; #'
            for runner in (run_m5.run_command, run_bench.run_command):
                with self.subTest(runner=runner.__module__):
                    result = runner([sys.executable, '-c', 'import sys; print(sys.argv[1])', value])
                    self.assertEqual(result.returncode, 0)
                    self.assertEqual(result.stdout.strip(), value)
                    self.assertFalse(marker.exists())

    def test_m5_go_toolchain_path_uses_platform_separator(self):
        with mock.patch.object(run_m5, 'GOROOT', '/some/toolchain'), \
             mock.patch.dict(os.environ, {'PATH': '/existing'}, clear=True):
            self.assertEqual(run_m5.go_env()['PATH'], os.path.join('/some/toolchain', 'bin') + os.pathsep + '/existing')

    def test_m5_generated_go_paths_are_literal_arguments(self):
        dangerous = '/tmp/a path/"$(touch SHOULD_NOT_EXIST)'
        compiler = '/tmp/go path/"$(touch SHOULD_NOT_EXIST)'
        invocations = []

        def fake_run(args, **kwargs):
            invocations.append((args, kwargs))
            result = mock.Mock(returncode=0, stdout='', stderr='')
            if len(args) == 1:
                result.stdout = 'fib=503283'
            return result

        with tempfile.TemporaryDirectory() as directory, \
             mock.patch.object(run_m5, 'MAGNOLIA', dangerous), \
             mock.patch.object(run_m5, 'GO_CMD', compiler), \
             mock.patch.object(run_m5, 'BUILD_TMP', directory), \
             mock.patch.object(run_m5.subprocess, 'run', side_effect=fake_run):
            checksum, _ = run_m5.run_kind('fib', 'magnolia-go')
            self.assertEqual(checksum, 'fib=503283')
            self.assertEqual(invocations[0][0][0], dangerous)
            self.assertEqual(invocations[1][0][0], compiler)
            for args, kwargs in invocations:
                self.assertIsInstance(args, list)
                self.assertFalse(kwargs.get('shell', False))
            self.assertEqual(invocations[0][0][1], 'build')
            self.assertEqual(invocations[1][0][1], 'build')

    def test_m5_missing_tool_is_a_caught_backend_failure(self):
        with mock.patch.object(run_m5, 'MAGNOLIA', '/definitely/missing/magnolia'):
            with self.assertRaisesRegex(RuntimeError, 'cannot execute'):
                run_m5.run_kind('fib', 'magnolia-b')

    def test_matrix_builder_passes_paths_without_shell(self):
        weird = '/tmp/tool name;$(touch SHOULD_NOT_EXIST)'
        calls = []

        def fake_run(args, **kwargs):
            calls.append((args, kwargs))
            return mock.Mock(returncode=0, stdout='', stderr='')

        # Build only the Magnolia executable; skip Goose and C++ compilation.
        with mock.patch.object(run_bench, 'MAGNOLIA', weird), \
             mock.patch.object(run_bench, 'GOOSE', '/absent/goose'), \
             mock.patch.object(run_bench, 'WORKLOADS', []), \
             mock.patch.object(run_bench.os.path, 'exists', return_value=False), \
             mock.patch.object(run_bench.subprocess, 'run', side_effect=fake_run):
            run_bench.build_all()
        self.assertEqual(calls[0][0], ['go', 'build', '-o', weird, '.'])
        self.assertFalse(calls[0][1].get('shell', False))


if __name__ == '__main__':
    unittest.main()
