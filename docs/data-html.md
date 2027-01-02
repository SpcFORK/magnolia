# HTML fragment construction

`import('data-html')` and `import('data').HTML` construct nodes with
`text(string)`, `comment(string)`, `element(tag, attrs, children)` and
`doctype()`. `serialize(nodeOrList)` returns `{type: :ok, value: string}` or
`{type: :error, kind: :html, error}`.

```oak
html := import('data').HTML
node := html.element('p', {title: 'A & B'}, [html.text('<hello>')])
result := html.serialize(node)
// <p title="A &amp; B">&lt;hello&gt;</p>
```

Text and attribute values are escaped. String and numeric attributes are
quoted; true is a boolean attribute, and false/null omit it. Supported void
elements produce `<br>`-style output and reject children. Names use a
restricted ASCII grammar. Invalid nodes, unsafe comment delimiters, raw-text
elements such as `script`, `style` and `noscript`, and trees over 128 levels or
10,000 nodes return errors. `title` and `textarea` accept text children only.
The serializer is eager; cyclic trees hit the depth limit.

This is **not an HTML parser or sanitizer**. In particular it permits event
handler attributes and dangerous URL schemes, and its name and raw-text
support are narrower than HTML. Do not render untrusted input as a live DOM
without a suitable sanitization policy. For highlighting arbitrary/incomplete
HTML source, see [web source support](web-languages.md).

## Programmatic composition

`tag(name, parts...)` builds the same node representation as `element`.
Tag and attribute names may be strings or atoms. String parts become escaped
text nodes, `attribute(name, value)` sets an
attribute, node parts become children, and nested lists flatten in order.
`classes([name, ...])` builds a `class` attribute from nonempty whitespace-free
string or atom tokens (at most 256 names and 65,536 bytes including separators).
`style(declarations)` builds a `style` attribute using
`data-css.serializeDeclarations`; invalid inputs return an error, which `tag`
propagates. If a name appears more than once, the last attribute wins. Attribute
iteration order is unspecified. These helpers construct data; they do not
create, attach, or mutate browser DOM nodes and do not execute callbacks.

```oak
html := import('data-html')
css := import('data-css')
colors := [css.declaration('color', 'rebeccapurple')]
page := [html.doctype(), html.tag('main', html.classes(['card', 'wide']),
 html.style(colors), html.tag('h1', 'Hello & welcome'))]
rendered := html.serialize(page)
// Check rendered.type before using rendered.value.
```

`stylesheet(rules)` constructs a special node rendered as a `<style>` element
from `data-css.serializeStylesheet`. It rejects any less-than character in the
result to prevent a raw-text closing tag from being injected into this element.
This also rejects some otherwise valid CSS. Generic `element('style', ...)`
remains unsupported. CSS values, selectors, URLs and HTML attributes are still
trusted inputs, not sanitized content. For a complete document see
`samples/build-web-page.oak`.

`fromXML(nodeOrList)` converts `data-xml` elements, text, CDATA and comments to
HTML nodes, then checks the result with the HTML serializer. It returns
`{type: :ok, value: nodeOrList}` or an HTML error. Attribute objects are copied;
HTML restrictions apply, so e.g. raw-text elements and children of void
elements are rejected. CDATA becomes ordinary escaped HTML text. Conversion
is limited to 128 levels and 10,000 nodes. XML parsing remains permissive; this
is neither an HTML parser nor a sanitizer. Nodes returned by the constructors
are mutable; validate at serialization after any changes.
