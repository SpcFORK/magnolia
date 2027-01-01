# Magnolia / Oak editor support

This extension provides syntax highlighting and bracket/quote configuration
for `.oak`, `.ok`, `.mag`, and `.mg` source files. It recognizes current
Magnolia/Oak syntax including `mc`, `fn`, `cs`, `if`, `with`, Unicode names,
single-quoted multiline strings, `//` comments, atoms, decimal/exponent,
hexadecimal and binary numbers, and operators such as `|>`, `<<`, `**`, and
`...`. This is lexical highlighting, not a parser, formatter, language server,
or a guarantee of backend support. Object-colon/atom ambiguity and incomplete
or unusual source may be highlighted approximately. Macro and function names
are not checked against bindings.

The runtime uses **single quotes** for strings and `//` for comments; `/* */`
is not a block comment. Highlighting does not add language features.

## VS Code installation

The repository supplies a source extension folder and a ZIP, not a `.vsix`
marketplace package. Copy this `oak-vscode` folder into your VS Code extensions
directory, or extract `tools/oak-vscode.zip` there so that the extracted
`oak-vscode/package.json` is directly under the extensions directory. The
default location is `~/.vscode/extensions/` on Linux/macOS and
`%USERPROFILE%\.vscode\extensions\` on Windows. Reload VS Code. For VS Code
variants, use that application's extensions directory instead. No Node/npm
installation is needed to use the extension.

## Vim installation

Copy `tools/oak.vim` to `~/.vim/syntax/oak.vim` (or a `syntax/oak.vim` directory
on Vim's `runtimepath`). Add the following to your vimrc, then reopen a source
file:

```vim
filetype on
syntax on
augroup magnolia_filetype
  autocmd!
  autocmd BufRead,BufNewFile *.oak,*.ok,*.mag,*.mg setfiletype oak
augroup END
```

On Windows choose a suitable directory in `:help runtimepath` instead of
assuming the Unix path. Vim identifier matching uses the buffer's `iskeyword`
setting, so custom settings can affect highlighting. The syntax file does not
alter indentation or folding.

## Development and verification

From the repository root:

```sh
npm ci --ignore-scripts --prefix tools/oak-vscode
npm test --prefix tools/oak-vscode
python3 -m unittest discover -s tools -p 'test_editor_vim.py' -v
python3 tools/oak-vscode/package.py --check
```

The Vim test skips if `vim` is unavailable; set `VIM_BIN` to an executable to
select another installation. Rebuild the deterministic source ZIP after
changing bundled files with `python3 tools/oak-vscode/package.py`. Tests exercise
actual TextMate/Oniguruma tokenization and Vim syntax groups, but do not cover
all language constructs or visual themes.
