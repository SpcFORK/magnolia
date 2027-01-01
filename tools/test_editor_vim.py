"""Headless Vim regression tests for the Magnolia syntax file.

Set VIM_BIN to a Vim executable; otherwise vim on PATH is used. Missing Vim is
reported as a skip. No plugins or user configuration are loaded.
"""
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest
from unittest import mock

ROOT = Path(__file__).resolve().parent.parent
TRUSTED_VIM_ROOTS = tuple(
    Path(p) for p in ('/usr/bin', '/usr/local/bin', '/bin', '/opt/homebrew/bin')
)


def _validated_vim_binary(candidate):
    """Resolve a caller-selected editor; this is not a sandbox for Vim."""
    if not candidate:
        return None
    path = Path(candidate)
    if path.name.lower() not in ('vim', 'nvim', 'vim.exe', 'nvim.exe'):
        return None
    if not path.is_absolute() and path.parent == Path('.'):
        found = shutil.which(str(path))
        if not found:
            return None
        path = Path(found)
    elif not path.is_absolute():
        return None
    path = path.absolute()
    try:
        resolved = path.resolve(strict=True)
    except (OSError, RuntimeError):
        return None
    # PATH lookup must obey the same trust boundary as an absolute selection.
    # Check the resolved target, so a symlink cannot escape a trusted root.
    if not any(root == resolved or root in resolved.parents for root in TRUSTED_VIM_ROOTS):
        return None
    if not resolved.is_file() or not os.access(resolved, os.X_OK):
        return None
    # Preserve the selected path: system /usr/bin/vim commonly resolves to
    # vim.basic, whose target basename must not make a valid Vim disappear.
    return str(path)


VIM = _validated_vim_binary(os.environ.get('VIM_BIN') or 'vim')


class VimBinarySelectionTests(unittest.TestCase):
    def test_missing_and_disallowed_names_are_rejected(self):
        self.assertIsNone(_validated_vim_binary(None))
        self.assertIsNone(_validated_vim_binary('/no/such/vim'))
        self.assertIsNone(_validated_vim_binary('/bin/sh'))

    def test_absolute_vim_symlink_can_target_a_distribution_binary(self):
        with tempfile.TemporaryDirectory() as directory:
            real = Path(directory) / 'vim.basic'
            real.write_text('fixture', encoding='utf-8')
            real.chmod(0o755)
            link = Path(directory) / 'vim'
            try:
                link.symlink_to(real)
            except (OSError, NotImplementedError):
                self.skipTest('symlinks unavailable')
            # Exercise the distribution-symlink case without making arbitrary
            # temporary executables trusted in production.
            with mock.patch(__name__ + '.TRUSTED_VIM_ROOTS', (Path(directory),)):
                self.assertEqual(_validated_vim_binary(link), str(link))
            self.assertIsNone(_validated_vim_binary(link))
            with mock.patch('shutil.which', return_value=str(link)):
                self.assertIsNone(_validated_vim_binary('vim'))
                with mock.patch(__name__ + '.TRUSTED_VIM_ROOTS', (Path(directory),)):
                    self.assertEqual(_validated_vim_binary('vim'), str(link))


@unittest.skipUnless(VIM, 'Vim not installed; set VIM_BIN to run')
class VimSyntaxTests(unittest.TestCase):
    def test_filetype_detection_for_all_extensions(self):
        with tempfile.TemporaryDirectory() as directory:
            temp = Path(directory)
            (temp / 'ftdetect').mkdir()
            shutil.copyfile(ROOT / 'tools/oak-filetype.vim', temp / 'ftdetect/magnolia.vim')
            output, script = temp / 'types.txt', temp / 'check.vim'
            def quote(value):
                return "'" + str(value).replace("'", "''") + "'"
            commands = [
                f'execute "set runtimepath^=" . fnameescape({quote(temp)})',
                'filetype on', 'let out = []',
            ]
            for extension in ('oak', 'ok', 'mag', 'mg'):
                commands += [f'execute "edit " . fnameescape({quote(temp / ("sample." + extension))})',
                             'call add(out, &filetype)']
            commands += [f'call writefile(out, {quote(output)})', 'qa!']
            script.write_text('\n'.join(commands) + '\n', encoding='utf-8')
            result = subprocess.run([VIM, '-Nu', 'NONE', '-n', '-es', '-S', str(script)],
                                    capture_output=True, text=True, timeout=30)
            self.assertEqual(result.returncode, 0, result.stderr)
            self.assertEqual(output.read_text().splitlines(), ['oak'] * 4)

    def test_syntax_groups_in_real_vim(self):
        cases = [
            ('mc twice(x) x + x', 'mc', 'oakKeyword'),
            ('cs Counter(start) start', 'Counter', 'oakClass'),
            ('cs λ?(x) x', 'λ?', 'oakClass'),
            (r"x := 'a\n'", r'\n', 'oakEscape'),
            ('fn valid?(x) true', 'valid?', 'oakFunction'),
            ('fn λ?(x) x', 'λ?', 'oakFunction'),
            ('x := :ready', ':ready', 'oakAtom'),
            ('x := :123', ':123', 'oakAtom'),
            ('x := ?', '?', 'oakNull'),
            ('x := 0xFF + 0b101 + 1e-9', '0xFF', 'oakNumber'),
            ('x := 0xFF + 0b101 + 1e-9', '0b101', 'oakNumber'),
            ('x := 0xFF + 0b101 + 1e-9', '1e-9', 'oakNumber'),
            ('rows.0.a |> f()', '|>', 'oakOperator'),
            ('xs...', '...', 'oakOperator'),
            ("x := 'not // a comment'", '//', 'oakString'),
            ("x := 'first", 'first', 'oakString'),
            ("second' // done", 'second', 'oakString'),
            ('// mc and 123', 'mc', 'oakComment'),
            ('mc? := 1', 'mc', 'oakIdentifier'),
            ('obj := {key:value}', 'value', 'oakIdentifier'),
            ('/* not a block comment */', 'not', 'oakIdentifier'),
            ('foo? := 1', '?', 'oakIdentifier'),
            ('foo! := 1', '!', 'oakIdentifier'),
            ('!foo', '!', 'oakOperator'),
        ]
        with tempfile.TemporaryDirectory() as directory:
            temp = Path(directory)
            source, script, output = (temp / name for name in ('sample.oak', 'check.vim', 'groups.txt'))
            source.write_text('\n'.join(line for line, _, _ in cases) + '\n', encoding='utf-8')

            def quote(value):
                return "'" + str(value).replace("'", "''") + "'"

            commands = [
                'set encoding=utf-8',
                'syntax clear',
                f'execute "edit " . fnameescape({quote(source)})',
                f'execute "source " . fnameescape({quote(ROOT / "tools/oak.vim")})',
                'let out = []',
            ]
            for row, (line, needle, _) in enumerate(cases, 1):
                col = len(line[:line.index(needle)].encode('utf-8')) + 1
                commands.append(f"call add(out, synIDattr(synID({row}, {col}, 1), 'name'))")
            commands += [f'call writefile(out, {quote(output)})', 'qa!']
            script.write_text('\n'.join(commands) + '\n', encoding='utf-8')
            result = subprocess.run([VIM, '-Nu', 'NONE', '-n', '-es', '-S', str(script)],
                                    capture_output=True, text=True, timeout=30)
            self.assertEqual(result.returncode, 0, result.stderr)
            groups = output.read_text(encoding='utf-8').splitlines()
            self.assertEqual(len(groups), len(cases))
            for (line, needle, expected), actual in zip(cases, groups):
                with self.subTest(line=line, needle=needle):
                    self.assertEqual(actual, expected)


if __name__ == '__main__':
    unittest.main()
