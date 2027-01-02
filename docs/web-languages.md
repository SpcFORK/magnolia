# HTML, XML and CSS source support

Magnolia provides **lossless source tokens and highlighting**, not browser or
standards-complete parsers for all three languages. From the CLI:

```sh
magnolia cat page.html --html
magnolia cat theme.css
magnolia cat --stdin --lang xml --html < document.xml
```

`.html`/`.htm`, `.xml`/`.xhtml`/`.svg` and `.css` are detected
case-insensitively; other extensions and stdin default to Magnolia. `--lang`
accepts `oak`, `html`, `xml`, or `css` and overrides detection. `--html`
selects HTML-span output; without it the output uses ANSI terminal colors.

```oak
syntax := import('syntax')
tokens := syntax.tokenizeWeb(:html, '<p class="a">Hi</p>')
// {type: :ok, tokens: [{type, text, pos, end}, ...]}
html := import('syntax-highlight').htmlLanguage('h1 { color: red }', :css)
```

`import('web-syntax').tokenize(language, source)` is the same tokenizer. It
returns a `:syntax` error for an unsupported language or non-string input.
Each token includes exact source `text`, a `[index, line, column]` starting
position (index is a zero-based Oak-string offset; line/column are one-based),
and an exclusive `end` offset. Joining the token texts reproduces the input,
including whitespace and incomplete input. Token categories include markup
tags, attributes, quoted values, entities, comments, declarations and raw
text; CSS adds names, at-keywords, hashes, numbers, comments and strings.

HTML raw text for `script`, `style`, `title`, `textarea`, `xmp`, `iframe`,
`noembed`, `noframes`, and `noscript` is recognized up to a case-insensitive
matching end tag; `plaintext` consumes the remaining source. The lexer treats
`noscript` as raw text (the scripting-enabled case) without detecting browser
scripting state. Raw content is not recursively highlighted as JavaScript or CSS. XML CDATA and processing instructions are distinguished.
CSS strings handle backslash escapes and `/* ... */` comments. These are
heuristic lexical classes: the tokenizer does not implement HTML tree
construction, all HTML raw-text/script states or character references, XML
namespaces/DTD validation, CSS escapes, URL tokens, nesting rules or all
error recovery in the standards. It is not incremental and is not a syntax
validator. Large inputs and nesting still incur normal Magnolia runtime costs.

`syntax-highlight.htmlLanguage(source, language)` returns escaped HTML spans;
`ansiLanguage` returns ANSI output. Both return an error object for unsupported
languages. `languageForPath(path)` implements CLI extension detection. Existing
`html` and `ansi` remain Magnolia-only. The website highlight route selects the
language from the filename, and its Markdown generator highlights fenced `oak`,
`html`, `xml`, and `css` examples. Rendered source is escaped for display; it
is not a sanitizer for markup subsequently interpreted as a live page.

## Extensible highlighting

`syntax-highlight.create()` creates an independent registry preloaded with Oak,
HTML, XML and CSS. The existing `html`, `ansi`, `htmlLanguage`, `ansiLanguage`,
`highlight` and `languageForPath` entry points use the shared default registry;
CLI and website callers therefore use the same token/render pipeline. Library
code may register providers on `syntax-highlight.defaultHighlighter`, or use
`create()` for isolation. The highlighter imports the Oak and web tokenizers
directly; it does not load the parser or macro expander. The CLI
`--lang` flag and website fenced-language list remain limited to the built-ins.

```oak
h := import('syntax-highlight').create()
h.register(:example, fn(source) {
  type: :ok, tokens: [{type: :word, text: source}]
}, ['.example'])
h.detect('page.EXAMPLE') // :example
h.render('<hello>', :example, :html) // escaped HTML spans
h.unregister(:example) // removes the language and its extensions
```

A provider returns `{type: :ok, tokens: [...]}` or an error. Tokens need atom
`type` values consisting only of ASCII letters, digits, `_` or `-`, and string
`text`; together those strings must cover the source exactly and in order.
The registry validates this before rendering. Built-in web tokens include
positions; custom providers and leading Oak whitespace need not. `render`
accepts `:html` or `:ansi`, while `renderWith(source, language, callback)`
passes each chunk, category and neighboring categories to a callback returning
a string. Token records are shallow-copied before callbacks execute; nested
metadata is not copied. Register rejects duplicates transactionally; detection
uses the longest case-insensitive registered extension and defaults to Oak.
`unregister` removes its keys rather than leaving null tombstones. Registry
instances and callbacks are synchronous, mutable, trusted code, not sandboxes.
Custom categories get HTML classes but need corresponding application styles;
unknown ANSI categories are uncolored for non-Oak languages. This API permits
other lexers; it does not provide parsers for every language or language
injection and does not make partial built-in lexers standards-complete.
`Virtual` and `Virtual-Bytecode` can import the built-in highlighter. Guest
callbacks nested inside returned registry objects are not generally bridged by
Virtual's host-function adapter, so custom guest providers/renderers through
that boundary are not qualified; register them in the host or use the guest's
own module implementation instead.

## Data APIs

`data.HTML` / `data-html` constructs and serializes bounded HTML fragments;
`data.CSS` / `data-css` parses declaration lists and builds restricted stylesheets; `data.XML` / `data-xml`
contains the existing permissive XML tree parser. See [HTML](data-html.md),
[CSS](data-css.md), and [XML](data-xml.md). These do not implement a browser
DOM, the CSS cascade, or strict XML. HTML and CSS content can contain dangerous
URLs, event-handler attributes, or values; none of these APIs sanitize input.
Never insert untrusted rendered markup into a live DOM without a suitable
sanitization policy.

## Design references

* The [WHATWG HTML syntax](https://html.spec.whatwg.org/dev/syntax.html)
  distinguishes void elements and raw-text elements, which is why HTML is not
  treated as XML here.
* [CSS Syntax Level 3](https://www.w3.org/TR/css-syntax-3/) specifies a much
  larger tokenization and parsing model than the highlighting subset here.
* [Tree-sitter highlighting](https://tree-sitter.github.io/tree-sitter/3-syntax-highlighting.html)
  separates categories, scopes and embedded-language injections; the present
  implementation provides categories only, not its parse trees or injections.
* The [Rust procedural macro reference](https://doc.rust-lang.org/reference/procedural-macros.html)
  discusses source spans and warns about unhygienic expansion. Magnolia now
  attaches call-site locations to expansion errors where available, but this
  does not provide lexical-context hygiene.
* [Racket syntax parsing](https://download.racket-lang.org/docs/5.1.1/html/syntax/stxparse-intro.html)
  motivates checking syntactic forms and pinpointing invalid input; Magnolia's
  validators and diagnostics are not an implementation of Racket syntax classes.

## Composition reference

The composable tag/attribute/class helpers were informed by the public
[`ywx` example](https://github.com/SHXYTEE/SHXYTEE.github.io/tree/main/ywx).
That example manipulates browser DOM nodes and includes an unsafe HTML-insertion
helper and a browser hash router. Magnolia's data constructors instead build
portable serializable values; they do not implement that DOM API, parse
arbitrary HTML, attach event handlers, or provide a browser router. The web
simulation only transports generated text and is not a browser.
