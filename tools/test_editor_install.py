"""Exercise the Windows editor installer in isolated, disposable profiles."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parent.parent


@unittest.skipUnless(os.name == 'nt', 'Windows batch and PowerShell required')
class WindowsEditorInstallerTests(unittest.TestCase):
    def test_batch_installs_and_updates_both_editors_without_touching_other_files(self):
        with tempfile.TemporaryDirectory(prefix='magnolia editor ') as directory:
            base = Path(directory)
            profile = base / 'profile with spaces'
            appdata = base / 'roaming'
            local = base / 'local'
            custom = base / 'custom extensions'
            env = os.environ.copy()
            env.update(USERPROFILE=str(profile), HOME=str(profile), APPDATA=str(appdata),
                       LOCALAPPDATA=str(local), VSCODE_EXTENSIONS=str(custom))
            for editor in (profile / '.vscode', profile / '.vscode-insiders',
                           profile / 'vimfiles', local / 'nvim'):
                editor.mkdir(parents=True)
            vs = [profile / '.vscode/extensions', profile / '.vscode-insiders/extensions', custom]
            vim = [profile / 'vimfiles', local / 'nvim']
            for parent in vs:
                folder = parent / 'oak-vscode'
                folder.mkdir(parents=True)
                (folder / 'package.json').write_text('old', encoding='utf-8')
                (folder / 'unrelated.txt').write_text('keep', encoding='utf-8')
            for folder in vim:
                (folder / 'syntax').mkdir()
                (folder / 'syntax/oak.vim').write_text('old', encoding='utf-8')
                (folder / 'other.txt').write_text('keep', encoding='utf-8')
            command = ['cmd.exe', '/d', '/c', str(ROOT / 'build.bat'), '--install-highlighting']
            for _ in range(2):
                result = subprocess.run(command, cwd=base, env=env, text=True,
                                        capture_output=True, timeout=30)
                self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
                for parent in vs:
                    folder = parent / 'oak-vscode'
                    for rel in ('package.json', 'language-configuration.json',
                                'syntaxes/oak.tmLanguage.json'):
                        self.assertEqual((folder / rel).read_bytes(),
                                         (ROOT / 'tools/oak-vscode' / rel).read_bytes())
                    self.assertEqual((folder / 'unrelated.txt').read_text(), 'keep')
                for folder in vim:
                    self.assertEqual((folder / 'syntax/oak.vim').read_bytes(),
                                     (ROOT / 'tools/oak.vim').read_bytes())
                    self.assertEqual((folder / 'ftdetect/magnolia.vim').read_bytes(),
                                     (ROOT / 'tools/oak-filetype.vim').read_bytes())
                    self.assertEqual((folder / 'other.txt').read_text(), 'keep')


if __name__ == '__main__':
    unittest.main()
