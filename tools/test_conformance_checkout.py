"""The byte-exact corpus oracles must survive a Windows-style checkout."""
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent.parent


class ConformanceCheckoutTests(unittest.TestCase):
    @unittest.skipUnless(shutil.which('git'), 'git required')
    def test_oracle_checkout_preserves_lf_with_autocrlf(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            oracle_paths = ['test/conformance/example.expected',
                            'test/conformance/example.js.expected']
            (root / 'test/conformance').mkdir(parents=True)
            for path in oracle_paths:
                (root / path).write_bytes(b'first\nsecond\n')
            shutil.copyfile(ROOT / '.gitattributes', root / '.gitattributes')

            def git(*args):
                subprocess.run(['git', '-c', 'core.autocrlf=true', *args],
                               cwd=root, check=True, capture_output=True)
            git('init', '-q')
            git('add', '.gitattributes', *oracle_paths)
            for path in oracle_paths:
                (root / path).unlink()
            git('checkout-index', '-f', *oracle_paths)
            for path in oracle_paths:
                with self.subTest(path=path):
                    self.assertEqual((root / path).read_bytes(), b'first\nsecond\n')


if __name__ == '__main__':
    unittest.main()
