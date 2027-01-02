import subprocess
import sys
import unittest
from pathlib import Path

SCRIPT = (Path(__file__).resolve().parents[2] / 'bench/bench-go-object-keys.py')


class BenchmarkArgumentTests(unittest.TestCase):
    def test_benchtime_rejects_invalid_and_oversized_input(self):
        for value in ('0ms', '10m', '1' * 10000 + 'ms'):
            with self.subTest(value_length=len(value), value_prefix=value[:8]):
                result = subprocess.run(
                    [sys.executable, str(SCRIPT), 'before', 'after', '--benchtime', value],
                    capture_output=True, text=True, timeout=5,
                )
                self.assertEqual(result.returncode, 2, result.stderr)
                self.assertIn('benchtime must be', result.stderr)


if __name__ == '__main__':
    unittest.main()
