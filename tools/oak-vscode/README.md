# Magnolia / Oak editor support

This extension provides syntax highlighting and bracket/quote configuration
for `.oak`, `.ok`, `.mag`, and `.mg` source files. It recognizes current
Magnolia/Oak syntax including `mc`, `fn`, `cs`, `if`, `with`, Unicode names,
single-quoted multiline strings, `//` comments, atoms, decimal/exponent,
hexadecimal and binary numbers, class declarations, member names, escapes,
and operators such as `|>`, `<<`, `**`, and `...`. This is lexical
highlighting, not a parser, formatter, language server, semantic symbol
resolver, or a guarantee of backend support. Object-colon/atom ambiguity and
incomplete or unusual source may be highlighted approximately. Names are not
checked against bindings.

The runtime uses **single quotes** for strings and `//` for comments; `/* */`
is not a block comment. Highlighting does not add language features.

## Windows installer

Run `build.bat --install-highlighting` from any working directory. It requires
Windows PowerShell but not Go, Node, or the full build. The normal `build.bat`
workflow also runs the installer before building. It detects VS Code Stable and
Insiders, `VSCODE_EXTENSIONS` when set, Vim, and Neovim using their standard
per-user configuration locations and executable/configuration presence. It
installs every detected editor, overwrites its Magnolia-owned files, preserves
unrelated files, and does not modify editor settings or vimrc. Reload the editor.
If Vim filetype detection or syntax is disabled in your configuration, enable
`filetype on` and `syntax on`. A custom `--extensions-dir`, portable editor,
nonstandard Vim runtimepath, or remote/WSL installation must be handled manually.

## VS Code installation

The repository supplies a source extension folder, not a `.vsix` marketplace
package. Copy this `oak-vscode` folder into your VS Code extensions directory.
Alternatively, run `python3 tools/oak-vscode/package.py` and extract the
resulting `tools/oak-vscode.zip` there so that `oak-vscode/package.json` is
directly under the extensions directory. The default location is
`~/.vscode/extensions/` on Linux/macOS and `%USERPROFILE%\.vscode\extensions\`
on Windows. Reload VS Code. For VS Code variants, use that application's
extensions directory instead. No Node/npm installation is needed to use it.

## Vim installation

Copy `tools/oak.vim` to `~/.vim/syntax/oak.vim` and
`tools/oak-filetype.vim` to `~/.vim/ftdetect/magnolia.vim` (or use the
corresponding directories on Vim's `runtimepath`). Ensure `filetype on` and
`syntax on` are enabled, then reopen the source file. On Windows the default
Vim directory is `%HOME%\vimfiles` (or `%USERPROFILE%\vimfiles` when HOME is
unset); Neovim normally uses `%LOCALAPPDATA%\nvim`. Filetype detection assigns
all four extensions to Oak, including `.mg`, which Vim may otherwise identify
as Modula-3; override the filetype manually when editing another language. Vim
identifier matching uses the buffer's `iskeyword` setting, so custom settings can affect
highlighting. The syntax file does not alter indentation or folding.

## Development and verification

From the repository root:

```sh
npm ci --ignore-scripts --prefix tools/oak-vscode
npm test --prefix tools/oak-vscode
python3 -m unittest discover -s test/tooling -p 'test_editor_vim.py' -v
python3 tools/oak-vscode/package.py --check
```

The Vim test skips if `vim` is unavailable; set `VIM_BIN` to an executable to
select another installation. Run `python -m unittest discover -s test/tooling -p
'test_editor_install.py' -v` on Windows to test the installer with isolated
profiles. Rebuild the deterministic source ZIP with `python3
tools/oak-vscode/package.py`. Tests exercise actual TextMate/Oniguruma
tokenization and Vim syntax groups, but do not cover all language constructs
or visual themes.

VS Code uses [TextMate grammars and theme scopes](https://code.visualstudio.com/api/language-extensions/syntax-highlight-guide);
[semantic tokens](https://code.visualstudio.com/api/language-extensions/semantic-highlight-guide)
would require a symbol-aware provider and are not implemented here. VS Code's
[extension locations and overrides](https://code.visualstudio.com/docs/configure/extensions/extension-marketplace)
and Vim's `:help runtimepath` explain where custom installations load files.
