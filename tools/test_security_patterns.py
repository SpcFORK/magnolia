"""Regression tests for bounded-time parsing of external tool output."""
import importlib.util
from pathlib import Path
import unittest

ROOT = Path(__file__).resolve().parents[1]
source = ROOT / "internal/flash-player-java/test_avm2_int.py"
spec = importlib.util.spec_from_file_location("avm2_tool", source)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class RuffleErrorMarkerTests(unittest.TestCase):
    def test_markers_are_case_insensitive(self):
        for data in (b"VerifyError", b"PANIC", b"Failed to Parse", b"AVM2: some Error"):
            with self.subTest(data=data):
                self.assertTrue(module.has_ruffle_error(data))

    def test_avm2_and_error_must_be_on_the_same_line_and_in_order(self):
        for data in (b"avm2\nerror", b"error then avm2", b"ok", b"avm2\r\nerror"):
            with self.subTest(data=data):
                self.assertFalse(module.has_ruffle_error(data))
        self.assertTrue(module.has_ruffle_error(b"prefix AVM2\rerror suffix"))

    def test_long_nonmatching_input(self):
        self.assertFalse(module.has_ruffle_error(b"avm2" * 100000))
        self.assertTrue(module.has_ruffle_error(b"avm2" * 100000 + b"ERROR"))


if __name__ == "__main__":
    unittest.main()
