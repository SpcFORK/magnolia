"""Fast tests for the benchmark verifier; no compiler or timing runs needed."""
import contextlib
import io
from pathlib import Path
import tempfile
import unittest
from unittest import mock

import run_m5


class M5VerificationTests(unittest.TestCase):
    def test_checked_in_oracle(self):
        self.assertEqual(run_m5._checksum("fib=503283", "test", "fib"), "fib=503283")
        for output in ("", "fib=1", "fib35=503283"):
            with self.subTest(output=output), self.assertRaises(RuntimeError):
                run_m5._checksum(output, "test", "fib")

    def run_ledger(self, side_effect):
        with tempfile.TemporaryDirectory() as directory:
            output = str(Path(directory) / "results.csv")
            stdout = io.StringIO()
            with mock.patch("sys.argv", ["run_m5.py", "--runs", "3", "--filter", "fib35", "--output", output]), \
                 mock.patch.object(run_m5, "run_kind", side_effect=side_effect), \
                 contextlib.redirect_stdout(stdout):
                status = run_m5.main()
            return status, Path(output).read_text(), stdout.getvalue()

    def test_every_repetition_is_verified(self):
        calls = 0

        def intermittent(workload, kind):
            nonlocal calls
            calls += 1
            return ("fib35=0" if calls == 2 else "fib35=9227465", 0.01)

        status, csv, text = self.run_ledger(intermittent)
        self.assertEqual(status, 1)
        self.assertIn("False", csv)
        self.assertIn("MISMATCH", text)
        self.assertNotIn("  PASS", text)

    def test_missing_backend_is_not_an_oracle_pass(self):
        def missing(workload, kind):
            if kind == "magnolia-go":
                raise RuntimeError("compile failed")
            return "fib35=9227465", 0.01

        status, csv, text = self.run_ledger(missing)
        self.assertEqual(status, 1)
        self.assertIn("False", csv)
        self.assertNotIn("  PASS", text)

    def test_all_backends_match(self):
        status, csv, _ = self.run_ledger(lambda workload, kind: ("fib35=9227465", 0.01))
        self.assertEqual(status, 0)
        self.assertIn("True", csv)


if __name__ == "__main__":
    unittest.main()
