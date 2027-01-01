" Magnolia / Oak syntax. Install as ~/.vim/syntax/oak.vim; associate file
" extensions as described in tools/oak-vscode/README.md.
if exists('b:current_syntax')
  finish
endif

" Identifier highlighting uses Vim's iskeyword setting for Unicode letters;
" ? and ! are allowed after an identifier, but not before it.
syntax match oakIdentifier /\%(\k\|[!?]\)\@<!\%(\k\&\D\)\%(\k\|[!?]\)*/
syntax match oakKeyword /\%(\k\|[!?]\)\@<!\%(if\|fn\|mc\|with\|cs\)\%(\k\|[!?]\)\@!/
syntax match oakBoolean /\%(\k\|[!?]\)\@<!\%(true\|false\)\%(\k\|[!?]\)\@!/
syntax match oakWildcard /\%(\k\|[!?]\)\@<!_\%(\k\|[!?]\)\@!/
syntax match oakNull /\%(\k\|[!?]\)\@<!?/
syntax match oakNumber /\%(\k\|[!?]\)\@<!\%(0[xX][0-9a-fA-F]\+\|0[bB][01]\+\|[0-9]\+\%(\.[0-9]\+\)\?\%([eE][+-]\?[0-9]\+\)\?\)/
" Colon after an identifier is commonly an object-key separator, not an atom.
syntax match oakAtom /\%(\k\|[!?)\]}]\)\@<!:[ \t]*\%(\%(\k\&\D\)\%(\k\|[!?]\)*\|0[xX][0-9a-fA-F]\+\|0[bB][01]\+\|[0-9]\+\%(\.[0-9]\+\)\?\%([eE][+-]\?[0-9]\+\)\?\)/
syntax match oakFunction /\%(\k\|[!?]\)\@<!\%(\k\&\D\)\%(\k\|[!?]\)*\ze[ \t]*(/
syntax match oakClass /\%(\<cs\>[ \t]\+\)\@<=\%(\k\&\D\)\%(\k\|[!?]\)*\ze[ \t]*(/
syntax match oakOperator /\.\.\.\|\*\*\|==\|>=\|<=\|!=\|>>\|<<\|:=\|<-\|->\||>\|[~+*\/%&|^><=!.\-]/
" Only // comments are recognized by the runtime; /* ... */ is not a comment.
syntax match oakTodo /\<\%(TODO\|NOTE\|XXX\)\>/ contained
syntax match oakComment /\/\/.*/ contains=oakTodo
syntax match oakShebang /\%^#!.*/
syntax match oakEscape /\\./ contained
syntax region oakString start=/'/ skip=/\\./ end=/'/ contains=oakEscape

highlight default link oakIdentifier Identifier
highlight default link oakKeyword Keyword
highlight default link oakBoolean Boolean
highlight default link oakWildcard Constant
highlight default link oakNull Constant
highlight default link oakNumber Number
highlight default link oakAtom Special
highlight default link oakFunction Function
highlight default link oakClass Type
highlight default link oakEscape SpecialChar
highlight default link oakOperator Operator
highlight default link oakComment Comment
highlight default link oakShebang Comment
highlight default link oakString String
highlight default link oakTodo Todo

let b:current_syntax = 'oak'
