# data-xml — XML Parser & Serializer

`import('data-xml')` provides XML parsing and serialization with support for elements, attributes, text, CDATA sections, comments, and self-closing tags.

## Quick Start

```oak
xml := import('data-xml')

// Parse XML
nodes := xml.parse('<root attr="val"><item>Hello</item><item>World</item></root>')
// nodes.0.tag => 'root'
// nodes.0.attrs.attr => 'val'

// Build and serialize XML
doc := xml.element('root', {version: '1.0'}, [
    xml.element('item', {}, [xml.text('Hello')])
    xml.element('item', {}, [xml.text('World')])
    xml.comment('end of list')
])
text := xml.serialize(doc)

// Query elements
first := xml.querySelector(nodes, 'item')
all := xml.querySelectorAll(nodes, 'item')
content := xml.textContent(nodes.0)
```

## Node Constructors

### `element(tag, attrs, children)`

Creates an element node: `{type: :element, tag, attrs, children}`.

### `text(content)`

Creates a text node: `{type: :text, content}`.

### `cdata(content)`

Creates a CDATA section node: `{type: :cdata, content}`.

### `comment(content)`

Creates a comment node: `{type: :comment, content}`.

## Serialization & Parsing

### `serialize(node)`

Converts an XML AST node (or list of nodes) to an XML string. Handles attribute escaping and entity encoding (`&amp;`, `&lt;`, `&gt;`, `&quot;`, `&apos;`).

### `decodeReferences(text)`

Decodes the same bounded subset of character references used by the parser,
without parsing a tree. Returns null for a non-string input. It is not the full
HTML character-reference algorithm.

### `parse(text)`

Parses XML text into a list of AST nodes. Supports:
- Elements with attributes
- Self-closing tags (`<tag/>`)
- CDATA sections (`<![CDATA[...]]>`)
- Comments (`<!--...-->`)
- Processing instructions (`<?...?>`)
- Text nodes with entity unescaping

## Query Functions

### `querySelector(nodes, sel)`

Finds the first element matching a tag name (depth-first search).

### `querySelectorAll(nodes, sel)`

Finds all elements matching a tag name.

### `textContent(node)`

Extracts all text content from a node and its children recursively.

## Notes

- Entity references `&amp;`, `&lt;`, `&gt;`, `&quot;`, `&apos;` are handled automatically.
- Attribute values support both `"` and `'` delimiters.
- The parser is permissive: it does not validate matching closing tags or XML well-formedness. It has no namespace, DTD or external-entity support. Do not use it as a security boundary.
- The five predefined entities and decimal (`&#65;`) and lowercase-`x` hexadecimal (`&#x41;`) numeric character references are decoded once, not recursively. Valid XML scalar values are encoded as UTF-8; invalid or unknown references remain literal. Reference buffering is bounded to 64 bytes, so longer references are left literal.
- Serialization splits `]]>` inside CDATA into adjacent CDATA sections. The legacy serializer does not validate element names, comment content, character validity or well-formedness; it is not a sanitizer.
- `data-html.fromXML` converts supported XML nodes to checked HTML nodes, treating CDATA as escaped text. See [HTML construction](data-html.md); it does not make the XML parser strict.
