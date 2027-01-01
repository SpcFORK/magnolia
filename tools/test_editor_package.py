"""Verify the shipped extension ZIP matches its source files."""
import importlib.util
import io
import unittest
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location('oak_editor_package', ROOT / 'tools/oak-vscode/package.py')
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class EditorPackageTests(unittest.TestCase):
    def test_archive_is_current_and_contains_only_runtime_files(self):
        data = package.archive_bytes()
        self.assertEqual(package.OUTPUT.read_bytes(), data)
        self.assertEqual(package.archive_bytes(), data)
        with zipfile.ZipFile(io.BytesIO(data)) as archive:
            expected = {'oak-vscode/' + name for name in package.FILES}
            self.assertEqual(set(archive.namelist()), expected)
            for name, source in package.FILES.items():
                self.assertEqual(archive.read('oak-vscode/' + name),
                                 source.read_bytes().replace(b'\r\n', b'\n'))


if __name__ == '__main__':
    unittest.main()
