import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]


class ConformanceShardsTest(unittest.TestCase):
    def test_inventory_has_real_cases_and_backends(self):
        entries = []
        for line in (ROOT / 'test/conformance/ci-cases.tsv').read_text().splitlines():
            if not line or line.startswith('#'):
                continue
            backends, case = line.split('\t')
            self.assertTrue(set(backends.split()) <= {'native', 'bytecode', 'js', 'go', 'c'})
            self.assertTrue(backends)
            self.assertTrue((ROOT / 'test/conformance' / (case + '.oak')).is_file(), case)
            self.assertTrue((ROOT / 'test/conformance' / (case + '.expected')).is_file(), case)
            entries.append((backends, case))
        self.assertTrue(entries)

    def test_shards_run_every_entry_once_and_reject_invalid_indices(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            conformance = root / 'test/conformance'
            conformance.mkdir(parents=True)
            shutil.copy(ROOT / 'test/conformance/run-ci-shard.sh', conformance)
            (conformance / 'ci-cases.tsv').write_text('# heading\nnative js\tfirst\nbytecode\tsecond\nc\tthird\ngo\tfourth\n')
            runner = conformance / 'run.sh'
            runner.write_text('#!/usr/bin/env bash\nprintf "%s|%s\\n" "$4" "$5" >> "$RECORD"\n')
            runner.chmod(0o755)
            record = root / 'record'
            env = dict(os.environ, RECORD=str(record))
            script = str(conformance / 'run-ci-shard.sh')
            for shard in range(3):
                subprocess.run([script, 'fake-magnolia', str(shard), '3'], env=env, check=True)
            self.assertCountEqual(record.read_text().splitlines(), ['native js|first', 'bytecode|second', 'c|third', 'go|fourth'])
            for shard, count in [('3', '3'), ('-1', '3'), ('x', '3'), ('0', '0')]:
                result = subprocess.run([script, 'fake-magnolia', shard, count], env=env, capture_output=True)
                self.assertNotEqual(result.returncode, 0)


if __name__ == '__main__':
    unittest.main()
