# CSS declaration lists

`import('data-css')` and `import('data').CSS` provide
`parseDeclarations(source)` and the construction functions below. Parsing
returns `{type: :ok, value: declarations}` or
`{type: :error, kind: :css, error, pos}`. Declarations are ordered
`{name, value}` records, so duplicate properties and custom-property case are
preserved. Comments become spaces. Quoted strings and nested parentheses,
brackets and braces preserve internal semicolons and colons.

```oak
css := import('data').CSS
result := css.parseDeclarations('color: red; --x: fn(a; b); color: blue')
// result.value has three records, in source order
```

This parses a **declaration list only** (such as the inside of a rule), not a
stylesheet, selectors or at-rules. Names use a restricted letter/digit,
underscore and hyphen grammar; escaped property names are not supported.
Values are retained as text: there is no CSS property/value validation,
`!important` interpretation, URL handling, cascade, layout, browser recovery,
or sanitization. Unbalanced blocks, incomplete strings/comments, missing
colons or empty values yield errors. It is not a security boundary. Input is
processed eagerly in memory and uses `web-syntax`; see [web source
support](web-languages.md) for lexical limitations.

## Building CSS

```oak
css := import('data-css')
styles := [css.declaration('color', 'red'), css.declaration('color', 'blue')]
inline := css.serializeDeclarations(styles) // :ok; "color: red; color: blue;"
rules := [css.rule('.card:hover', styles)]
sheet := css.serializeStylesheet(rules) // :ok; ".card:hover { color: red; color: blue; }"
```

Both serializers return `{type: :ok, value: string}` or a CSS error. They
preserve rule/declaration order and duplicate properties. `declaration` accepts
string or atom names (normalized to strings); values must be strings. Values
are parsed as a single declaration and must survive
that parse unchanged, so extra top-level semicolons, comments and leading or
trailing whitespace are rejected. Backslash escapes outside quoted strings
are rejected because the lexer does not interpret them; quoted escapes are
retained. Nested blocks and quoted semicolons are
supported by the existing declaration tokenizer. Selectors are restricted
fragments: balanced parentheses/brackets are accepted, while braces,
semicolons, comments, backslash escapes and at-rules are not. This check is
not a complete CSS selector grammar or semantic validator; some accepted
fragments may not be meaningful CSS.

There can be at most 256 declarations per list and 256 rules per stylesheet;
individual names, values and selectors are limited to 4,096 Oak-string bytes,
and generated declaration lists and stylesheets to at most 65,536 bytes.
Values and selectors remain trusted CSS and can contain unsafe URLs or other
behavior. These APIs do not implement a cascade or sanitize input. For a
bounded `<style>` node and inline attributes, see [HTML](data-html.md).
