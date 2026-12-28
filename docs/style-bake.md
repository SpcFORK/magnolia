# Retained UI styles (`style-bake`)

`style-bake` compiles Magnolia's bounded utility-token grammar to property maps
used by `ui-core`. This is not general CSS or a complete Tailwind parser.

```oak
styles := import('style-bake')
parsed := styles.compileClassString('flex flex-col gap-4 p-4 bg-slate-50')
if parsed.ok? -> print(string(parsed.props))

table := styles.emptyTable()
id := styles.ensureClass(table, 'text-lg font-semibold') // -1 on failure
binary := styles.encodeTable(table)
restored := styles.decodeTable(binary) // check restored.type before use
```

`parseToken` recognizes one utility; `compileClassString` rejects the entire
string when a token is unknown and returns `{ok?, props/error}`. Examples
include `flex-row`, `flex-col`, spacing, a bounded palette, text size/weight,
and `overflow-hidden`; consult `parseToken` and `_parseSized` for the actual
grammar. Tokens with CSS pseudo-selectors such as `hover:bg-red` are not
supported. Do not treat this permissive parser as validation of untrusted CSS;
for example, the current `#rrggbb` parser maps invalid hex digits to zero.

`emptyTable`, `ensureClass`, `ensureProps`, and `getStyle` manage style IDs;
`ensureProps` inserts a property map without class-string deduplication.
`encodeTable` emits an MGST binary string; `decodeTable` parses it with
structural checks and returns a result object. The decoded table does not
recover the original class-string lookup. Version and compatibility limits
are defined in source and `ui-surface`, not by this guide.

See [ui-sdk](ui-sdk.md) for applying styles and [GUI/UI guide](gui-ui-guide.md)
for rendering and input limitations.
