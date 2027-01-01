import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent.parent
HELPER = ROOT / 'tools/trusted-project-file.cjs'


@unittest.skipUnless(shutil.which('node'), 'node is required')
class ProjectFileTests(unittest.TestCase):
    def invoke(self, file, extension='.mjs'):
        return subprocess.run(
            ['node', '-e', "require(process.argv[1])(process.argv[2], process.argv[3], 'bundle')",
             str(HELPER), str(file), extension],
            cwd=ROOT, capture_output=True, text=True, timeout=10,
        )

    def test_regular_files_are_contained_and_symlinks_cannot_escape(self):
        (ROOT / 'tmp').mkdir(exist_ok=True)
        with tempfile.TemporaryDirectory(dir=ROOT / 'tmp') as inside, tempfile.TemporaryDirectory() as outside:
            good = Path(inside) / 'generated.mjs'
            good.write_text('export default {};', encoding='utf8')
            external = Path(outside) / 'other.mjs'
            external.write_text('export default {};', encoding='utf8')
            self.assertEqual(self.invoke(good).returncode, 0)
            self.assertNotEqual(self.invoke(good, '.js').returncode, 0)
            self.assertNotEqual(self.invoke(external).returncode, 0)
            link = Path(inside) / 'link.mjs'
            try:
                os.symlink(external, link)
            except (OSError, NotImplementedError):
                return
            self.assertNotEqual(self.invoke(link).returncode, 0)


if __name__ == '__main__':
    unittest.main()
