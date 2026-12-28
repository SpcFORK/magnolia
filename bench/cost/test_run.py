import copy
from pathlib import Path
import tempfile
import unittest

import run


TEXT = """goos: linux
BenchmarkEntityCost/field_read/vm-1 1000 2500 ns/op 128 entities/op 19.531 ns/entity 512 B/op 8 allocs/op
BenchmarkEntityCost/field_read/vm-1 2000 2700 ns/op 128 entities/op 21.094 ns/entity 640 B/op 10 allocs/op
BenchmarkEntityRuntime/box_cached_int-1 100000 1.1 ns/op 0 B/op 0 allocs/op
PASS
"""


class CostReportTests(unittest.TestCase):
    def test_samples_and_entity_denominators(self):
        records = run.parse_benchmarks(TEXT)
        self.assertEqual(len(records), 3)
        summary = run.summarize(records)
        row = summary["BenchmarkEntityCost/field_read/vm"]
        self.assertEqual(row["samples"], 2)
        self.assertEqual(row["metrics"]["ns/op"]["median"], 2600)
        self.assertEqual(row["metrics"]["ns/op"]["mad"], 100)
        self.assertEqual(row["metrics"]["allocs/entity"]["median"], 9 / 128)
        self.assertEqual(row["metrics"]["B/entity"]["median"], 576 / 128)

    def test_malformed_metric_fails_closed(self):
        for text in ("BenchmarkX 1 NaN ns/op", "BenchmarkX 0 1 ns/op", "BenchmarkX 10 1 ns/op 2 ns/op", "BenchmarkX 1 1 ns/op 2"):
            with self.subTest(text=text), self.assertRaises(ValueError):
                run.parse_benchmarks(text)

    def test_missing_metric_repetition_fails(self):
        records = run.parse_benchmarks(TEXT)
        del records[1]["metrics"]["B/op"]
        with self.assertRaises(ValueError):
            run.summarize(records)

    def test_changed_denominator_fails(self):
        records = run.parse_benchmarks(TEXT)
        records[1]["metrics"]["entities/op"] = 129
        with self.assertRaises(ValueError):
            run.summarize(records)

    def report(self):
        return {"schema": 1, "contract": run.CONTRACT,
                "provenance": {k: "same" for k in ("go_version", "goos", "goarch", "cpu", "gomaxprocs", "aot_env")},
                "summary": run.summarize(run.parse_benchmarks(TEXT))}

    def test_zero_allocation_regression(self):
        old = self.report()
        new = copy.deepcopy(old)
        key = "BenchmarkEntityRuntime/box_cached_int"
        new["summary"][key]["metrics"]["allocs/op"]["median"] = 1
        alerts = run.compare(new, old, 0.1)
        row = next(r for r in alerts if r.get("benchmark") == key and r.get("metric") == "allocs/op")
        self.assertTrue(row["regression_alert"])
        self.assertIsNone(row["fraction"])
        self.assertEqual(row["statistical_significance"], "not_tested")

    def test_missing_benchmarks_are_not_passes(self):
        old = self.report()
        new = copy.deepcopy(old)
        del new["summary"]["BenchmarkEntityRuntime/box_cached_int"]
        alerts = run.compare(new, old, 0.1)
        self.assertTrue(any(r.get("status") == "missing" for r in alerts))

    def test_incompatible_environment_rejected(self):
        for key in ("schema", "contract"):
            old = self.report()
            old[key] = "different"
            with self.assertRaises(ValueError):
                run.compare(self.report(), old, 0.1)
        old = self.report()
        old["provenance"]["cpu"] = "different"
        with self.assertRaises(ValueError):
            run.compare(self.report(), old, 0.1)

    def test_empty_baseline_rejected(self):
        baseline = self.report()
        baseline["summary"] = {}
        with self.assertRaises(ValueError):
            run.compare(self.report(), baseline, 0.1)

    def test_benchtime_grammar(self):
        valid = ("1ns", "123us", "9ms", "1s", "2m", "3x", "0.01s", "1.00ms", "12.345x")
        invalid = ("", "0s", "0.0s", "00.1s", ".1s", "1.s", "-1s", "+1s", "1e2s", "1", "1h", "١s", "1s\n")
        for value in valid:
            with self.subTest(value=value):
                self.assertTrue(run.valid_benchtime(value))
        for value in invalid:
            with self.subTest(value=value):
                self.assertFalse(run.valid_benchtime(value))

    def test_long_benchtime_inputs(self):
        self.assertFalse(run.valid_benchtime("0." + "0" * 200000 + "s"))
        self.assertFalse(run.valid_benchtime("1" * 200000 + "!s"))
        self.assertTrue(run.valid_benchtime("0." + "0" * 200000 + "1s"))

    def test_rejects_generated_code_and_path_injection(self):
        valid = {"name": "field_read", "expected": 42, "entities_per_batch": 128}
        for change in ({"name": "../escape"}, {"name": 'x"; panic("bad")'},
                       {"expected": "0); panic(1)"}, {"expected": True},
                       {"entities_per_batch": 0}, {"entities_per_batch": "1;panic(1)"}):
            with self.subTest(change=change), self.assertRaises(ValueError):
                run.aot_driver(dict(valid, **change), 128)
        with self.assertRaises(ValueError):
            run.aot_driver(valid, "128); panic(1)")

    def test_inventory_confines_sources_and_rejects_duplicates(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            fixtures = root / "fixtures"
            fixtures.mkdir()
            source = fixtures / "field_read.oak"
            source.write_text("fixture")
            row = {"name": "field_read", "expected": 42, "entities_per_batch": 128, "source": str(source)}
            inventory = {"schema": 1, "n": 128, "fixtures": [row]}
            run.validate_inventory(inventory, fixtures)
            outside = root / "field_read.oak"
            outside.write_text("not a fixture")
            with self.assertRaises(ValueError):
                run.validate_inventory(dict(inventory, fixtures=[dict(row, source=str(outside))]), fixtures)
            with self.assertRaises(ValueError):
                run.validate_inventory(dict(inventory, fixtures=[row, row]), fixtures)
            link = fixtures / "alias.oak"
            try:
                link.symlink_to(outside)
            except OSError:
                return  # Symlink creation can require special Windows privileges.
            with self.assertRaises(ValueError):
                run.validate_inventory(dict(inventory, fixtures=[dict(row, name="alias", source=str(link))]), fixtures)

    def test_generated_driver_uses_oracle(self):
        text = run.aot_driver({"name": "x", "expected": 42, "entities_per_batch": 128}, 128)
        self.assertIn('b.Run("x/aot_go"', text)
        self.assertIn('oracle before timing', text)
        self.assertIn('oracle after timing', text)
        self.assertIn('fn(int(128))', text)
        self.assertIn('int(42)', text)


if __name__ == "__main__":
    unittest.main()
