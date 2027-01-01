# JSON Library (json)

## Overview

`libjson` implements a JSON parser and serializer for converting between Oak values and JSON strings. It handles all standard JSON types and provides robust error handling for invalid JSON.

## Import

```oak
json := import('json')
// or destructure specific functions
{ serialize: serialize, parse: parse } := import('json')
```

## Functions

### `serialize(value)`

Converts an Oak value to its JSON string representation.

**Supported Types:**

- `null`, `empty`, `function` → `"null"`
- `string` → JSON string (with escaping)
- `atom` → JSON string (converts to string)
- `int`, `float`, `bool` → JSON number/boolean
- `list` → JSON array `[...]`
- `object` → JSON object `{...}`

**JSON Escaping:**

The following characters are escaped in strings:
- `\t` → `\\t` (tab)
- `\n` → `\\n` (newline)
- `\r` → `\\r` (carriage return)
- `\f` → `\\f` (form feed)
- `"` → `\\"` (quote)
- `\\` → `\\\\` (backslash)

```oak
{ serialize: serialize } := import('json')

// Simple values
serialize(42) // => "42"
serialize(3.14) // => "3.14"
serialize(true) // => "true"
serialize(?) // => "null"
serialize('hello') // => '"hello"'

// Composite values
serialize([1, 2, 3]) // => "[1,2,3]"
serialize({name: 'Alice', age: 30})
// => '{"name":"Alice","age":30}'

// Nested structures
serialize({
    users: ['Alice', 'Bob']
    count: 2
    active: true
})
// => '{"users":["Alice","Bob"],"count":2,"active":true}'

// Atoms convert to strings
serialize(:success) // => '"success"'

// Functions become null
serialize(fn(x) x + 1) // => "null"

// Special characters are escaped
serialize('Hello\nWorld') // => '"Hello\\nWorld"'
serialize('Say "Hi"') // => '"Say \\"Hi\\""'
```

### `parse(jsonString)`

Parses a JSON string and returns its Oak representation. Returns `:error` if the JSON is invalid.

**JSON to Oak Type Mapping:**

- JSON `null` → Oak `?`
- JSON string → Oak string
- JSON number → Oak `int` or `float`
- JSON boolean → Oak `true` or `false`
- JSON array → Oak list `[]`
- JSON object → Oak object `{}`

**Error Handling:**

Returns `:error` for:
- Invalid JSON syntax
- Unterminated strings
- Malformed numbers
- Missing commas or brackets
- Unexpected characters

```oak
{ parse: parse } := import('json')

// Simple values
parse('42') // => 42
parse('3.14') // => 3.14
parse('true') // => true
parse('null') // => ?
parse('"hello"') // => 'hello'

// Lists
parse('[1, 2, 3]') // => [1, 2, 3]
parse('["a", "b", "c"]') // => ['a', 'b', 'c']

// Objects
parse('{"name": "Alice", "age": 30}')
// => {name: 'Alice', age: 30}

// Nested structures
parse('{
    "users": ["Alice", "Bob"],
    "count": 2,
    "active": true
}')
// => {users: ['Alice', 'Bob'], count: 2, active: true}

// Whitespace is ignored
parse('  {  "a"  :  1  }  ') // => {a: 1}

// Escaped characters
parse('"Hello\\nWorld"') // => 'Hello\nWorld'
parse('"Say \\"Hi\\""') // => 'Say "Hi"'

// Error cases
parse('invalid') // => :error
parse('{broken') // => :error
parse('{"key": }') // => :error (missing value)
```

The legacy reader is permissive and is not a strict JSON validator; for
example, it accepts some missing or trailing commas. Validate untrusted JSON
with an appropriate strict parser.

### Exact signed 64-bit integers

`Int64(value)` wraps an `int64.long` limb value for `serializeLongs`, which
emits its exact signed decimal JSON number even when it exceeds JavaScript's
safe integer range. It returns `:error` for malformed wrappers, including
nested ones. The wrapper borrows its value and is revalidated at serialization.
`int64?(value)` identifies this wrapper. Raw limb records remain normal JSON
objects, and ordinary `serialize` is unchanged. Objects with
`__json_i64__: true` are reserved for the opt-in serializer.

`parseLongs(text)` turns **every integer token**, including small integers,
into such a wrapper. It rejects signed overflow, integer leading zeros,
incomplete or trailing input, and numeric mantissas or exponents longer than
4,096 characters; signed integer text including its sign is also limited to
4,096 characters. Decimal-point and exponent numbers remain ordinary Oak
floats, so they are not exact 64-bit integers. Aside from requiring complete
input and checking integer tokens, `parseLongs` shares the permissive legacy
reader: it is **not** a strict JSON validator. `serializeLongs` likewise
retains the existing serializer's behavior for ordinary floats and values.
A conventional JavaScript `JSON.parse` will still round large numbers; use an
exact-aware reader at the receiving end.

```oak
json := import('json')
i64 := import('int64')
v := i64.long(2097152, 1)
wire := json.serializeLongs({id: json.Int64(v)})
// wire is '{"id":9007199254740993}'
decoded := json.parseLongs(wire)
i64.toText(decoded.id.value) // '9007199254740993'
```

### Unicode text mode

The original `serialize` and `parse` deliberately preserve arbitrary Oak
**bytes**, escaping each non-ASCII byte as a `\u00xx` unit. That is useful for
binary round trips but is not standard Unicode JSON text. The opt-in pair
`serializeUnicode(value)` and `parseUnicode(text)` instead interprets strings
as standard UTF-8:

- Serialization retains valid UTF-8, escapes ASCII JSON controls and returns
  `:error` if any string or object key contains invalid UTF-8.
- Parsing accepts standard UTF-8 and JSON string escapes, combines UTF-16
  surrogate pairs, and rejects malformed UTF-8, invalid escapes, unescaped
  controls, and lone surrogates. It requires complete input.
- `serializeUnicodeLongs` and `parseUnicodeLongs` combine this text mode with
  the explicit exact-int64 wrappers above. Without `Longs`, numbers use the
  ordinary parser and serializer.

These methods share the existing reader's **permissive non-string grammar**;
for example, they do not establish strict comma or number syntax. They impose
no global input, nesting or allocation limit and are not a security validator.
Apply appropriate limits and validation to untrusted data. Unpaired surrogate
escapes are rejected because they do not represent Unicode scalar values.

```oak
j := import('json')
j.parseUnicode('"\\u00e9 \\ud83d\\ude00"') // 'é 😀'
j.serializeUnicode('é 😀') // '"é 😀"'
```

Do not mix the binary and Unicode pairs to round-trip arbitrary non-ASCII
bytes: `parseUnicode(serialize(value))` interprets each escaped byte as a
Unicode code point.

## Examples

### API Data Handling

```oak
json := import('json')

// Serialize request payload
requestData := {
    username: 'alice'
    email: 'alice@example.com'
    preferences: {
        theme: 'dark'
        notifications: true
    }
}

payload := serialize(requestData)
// => '{"username":"alice","email":"alice@example.com",...}'

// Parse API response
response := '{"status":"success","userId":123,"token":"abc123"}'
data := parse(response)

if data != :error -> {
    println('User ID: ' + string(data.userId))
    println('Token: ' + data.token)
}
```

### Configuration Files

```oak
{ serialize: serialize, parse: parse } := import('json')
{ writeFile: writeFile, readFile: readFile } := import('fs')

// Save configuration
config := {
    server: {
        port: 8080
        host: 'localhost'
    }
    database: {
        url: 'postgres://localhost/mydb'
        maxConnections: 10
    }
}

writeFile('config.json', serialize(config))

// Load configuration
fn loadConfig {
    content := readFile('config.json')
    if content != ? -> parse(content)
}

loadedConfig := loadConfig()
if loadedConfig != :error -> {
    println('Server port: ' + string(loadedConfig.server.port))
}
```

### Data Validation

```oak
{ parse: parse } := import('json')

fn validateJSON(jsonStr) if parsed := parse(jsonStr) {
    :error -> {
        println('Invalid JSON!')
        false
    }
    _ -> {
        println('Valid JSON')
        true
    }
}

validateJSON('{"valid": true}') // => Valid JSON, returns true
validateJSON('{invalid}') // => Invalid JSON!, returns false
```

### Round-Trip Conversion

```oak
{ serialize: serialize, parse: parse } := import('json')

original := {
    name: 'Product'
    price: 29.99
    tags: ['new', 'featured']
    inStock: true
}

// Serialize and parse back
jsonStr := serialize(original)
restored := parse(jsonStr)

// Values are preserved
restored.name // => 'Product'
restored.price // => 29.99
restored.tags // => ['new', 'featured']
restored.inStock // => true
```

### Working with Arrays

```oak
{ serialize: serialize, parse: parse } := import('json')

// Serialize list of objects
users := [
    {id: 1, name: 'Alice'}
    {id: 2, name: 'Bob'}
    {id: 3, name: 'Charlie'}
]

jsonArray := serialize(users)
// => '[{"id":1,"name":"Alice"},{"id":2,"name":"Bob"},...]'

// Parse and process
parsedUsers := parse(jsonArray)
with map(parsedUsers) fn(user) user.name
// => ['Alice', 'Bob', 'Charlie']
```

## Implementation Notes

- Serialization produces compact JSON (no extra whitespace)
- Parsing is whitespace-tolerant
- Numbers are automatically typed as `int` or `float` based on content
- Object key order is not guaranteed to be preserved
- Atoms are serialized as strings (no way to distinguish on parse)
- Functions, `empty`, and `null` all serialize to `"null"`
- The parser uses a stateful reader for efficient character-by-character processing
- Error recovery is not attempted—first error causes `:error` return

## Limitations

- No pretty-printing option (always compact)
- No streaming parser (entire string must be in memory)
- No custom serialization hooks
- Cannot distinguish between atoms and strings after round-trip
- Not a strict JSON validator; some malformed container separators are accepted
- Ordinary numeric parsing may lose precision; `parseLongs` preserves bounded
  signed integer tokens, but not decimal or exponent forms

## Related Functions

Uses these imports from other Oak libraries:
- `std.default()`, `std.slice()`, `std.map()` - Utilities
- `str.space?()`, `str.join()` - String operations

## Error Handling

Always check for `:error` when parsing untrusted JSON:

```oak
{ parse: parse } := import('json')

fn safeParseJSON(str) if result := parse(str) {
    :error -> {
        println('JSON parse error')
        ? // Return null or default value
    }
    _ -> result
}
```
