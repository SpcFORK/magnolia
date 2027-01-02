# Voxel tooling

**Status: experimental and incomplete.** These libraries provide an Oak-native
Voxel front end and two AST conversion paths. Successful parsing or source
generation does **not** guarantee that the output executes or preserves
Voxel/Oak semantics. In particular, the Voxel runtime and reverse conversion
cover only subsets of their languages. Review the diagnostics and limitations
below before using generated code.

The libraries are opt-in; they are embedded but are not automatically loaded.

| Library | Purpose |
| --- | --- |
| `voxel-tokenize` | Tokenize Voxel source into positioned tokens. |
| `voxel-parse` | Parse Voxel source into `voxel*` nodes. |
| `ast-voxel` | Construct, traverse and render Voxel ASTs; convert between Voxel and Oak ASTs. |
| `voxel-runtime` | Partial runtime helpers for Voxel-to-Oak output. |

## Tokenize and parse

```oak
lexer := import('voxel-tokenize')
parser := import('voxel-parse')

lexed := lexer.tokenize('var x = 1;')
// { tokens, errors, ok }; each token has type, val and [offset, line, col].
parsed := parser.parse('var x = 1;', { moduleName: 'main' })
// { ast, errors, warnings, ok }; ast.type is :voxelModule on success.
```

For multiple related modules, pass a shared `enumState` created with
`parser.newEnumState()`. Parse errors carry `error`, `line`, and `col` fields.
The parser-check utility accepts one or more files:

```sh
magnolia tools/voxel/parse-check.oak path/to/main.vxl
```

## Convert source

```oak
voxel := import('ast-voxel')
result := voxel.voxelToOak('var n = 1 + 2;')
// { oak, diagnostics, errors, ok }; oak includes required runtime imports.

back := voxel.oakToVoxel('x := 1')
// { voxel, diagnostics, errors, ok }; unsupported Oak nodes fail closed.
```

`voxelToOak` reports lexical, parse and missing-runtime-helper failures through
`errors`. An `ok` result does not guarantee semantic equivalence: diagnostics
are currently advisory and do not enumerate every semantic difference.
`oakToVoxel` rejects some unsupported AST nodes, but supported constructs can
still differ semantically. Neither direction is a lossless round trip.

For AST-level work, use `transpileToOak`, `fromOak`, `walkVoxel`, and
`renderVoxel`. `clearDiagnostics()` resets accumulated diagnostics and
`takeDiagnostics()` returns and clears them. `setStrictTranspile(true)` makes
some unsupported Voxel nodes into error nodes, but it is not a complete
runtime or semantic validation mode. See [transpile middleware](transpile.md)
for the opt-in module adapter; it does not insert runtime imports.

## Implemented list methods

The current runtime handles `push`, `unshift`, `insert`, `pop`, `shift`,
`removeAt`, `remove`, `clear`, `indexOf`, `contains`, `join`, `concat`,
`forEach`, `map`, `filter`, `find`, `findIndex`, and `reduce`. Callback
methods use the list length at the beginning of the call and propagate throw
signals returned by transpiled callbacks. Identity-sensitive searches still
approximate scalar identity, and shrinking methods have the alias limitation
below. Non-shrinking list methods and implemented string methods can be stored
as bound function values. Stored shrinking methods cannot write back to their
receiver and are not supported; their use is diagnosed.

## Implemented string methods

The runtime provides `toNumber`, `toBuffer`, `reverse`, `cutStart`, `cutEnd`,
`padStart`, `padEnd`, `byteAt`, `substring`, `repeat`, `startsWith`,
`endsWith`, and `split` for ordinary string values. Byte and buffer results
are represented as Oak numbers and lists and are diagnosed by the lowering.
For well-formed UTF-8, string `length`, character indexing and `substring`
use Unicode code points; `size` and `byteAt` use bytes. Reverse, cut and pad
remain byte-oriented, following the current reference runtime. Malformed UTF-8
is treated as individual bytes by Magnolia and is not a claim of Voxel parity.
An empty split delimiter returns null rather than attempting an endless split.

## Implemented object methods

Object `length`, `keys`, `values`, `pairs`, `keyOf`, `forEach`, `map`,
`filter`, `find`, `findKey`, and `reduce` have partial runtime support.
Enumeration includes own and inherited keys with duplicates removed; callback
methods take a snapshot of the keys. The order within an object follows Oak's
arbitrary key order, not Voxel insertion order, so order-dependent results can
differ. Prototype traversal is bounded, and only string object keys are
currently supported. Unlike Voxel's immutable `keys` list, the returned Oak
list is mutable; changing it does not change the object. Method values can be
stored as bound functions.

## Initial class support

Class values, construction, instance methods, dynamic `this`, inherited value
lookup, getters/setters, `super` calls, and direct/recursive prototype tests
have initial runtime support. Prototype lookup is bounded to 32 levels. Prototype metadata is stored separately from object keys
and currently retains registered objects for the process lifetime. Dynamic
`this` is process-global and is not safe for concurrent Voxel executions.
Full class/prototype semantics remain unfinished; unsupported runtime helpers
are rejected by `voxelToOak`.

## Current limitations

- Some class/prototype behavior, many standard-library methods, imports and
  syscalls lack runtime support.
  The source wrapper rejects missing helpers; AST-level conversion leaves
  linking and validation to the caller.
- Numbers currently use Oak's integer/float64 arithmetic instead of Voxel's
  float32 arithmetic. Number stringification approximates Voxel's six-digit
  output and can differ near rounding thresholds. Bitwise helpers use 32-bit
  values; out-of-range shift counts return null.
- Voxel `===` checks identity even for scalar values; Oak compares scalar
  values, so generated equality and list `remove` can differ. Assignments can
  target visible outer variables, but closures and variable scoping still
  differ. Voxel byte and buffer types are not distinct
  from the current Oak numeric/list representations.
- Shrinking list calls (`pop`, `shift`, `removeAt`, `remove`, `clear`) rebind
  an assignable receiver to a replacement list. Other aliases retain the old
  list. A diagnostic is emitted for this case. Compound assignable receivers
  and their keys are evaluated once; nonassignable receivers cannot be rebound
  and are diagnosed. Oak object key iteration does not preserve Voxel's
  insertion order.
- Signals implement part of Voxel's control flow. A thrown signal from a
  standalone call can reach an enclosing `try`/`catch`, including from list and object
  callbacks. Throws nested inside larger expressions are not reliably
  propagated; exception and early-return behavior still requires further work.
- Oak-to-Voxel output is limited to a subset of expressions and functions;
  destructuring, classes, overloaded operators and other unsupported nodes
  are rejected. Even accepted nodes may differ for identity, identifier
  collisions, closures, imports and runtime-specific operations.

The test suite can be run with `magnolia test/main.oak voxel` after rebuilding
the binary, since Magnolia embeds `lib/` at build time.

The multibyte `Tést © £10` size, length and character vectors are grounded in
[Voxel's string fixture](https://github.com/Voxellius/Voxel/blob/4c6a4d074f3839f8a2cb066cf87dbc166ea0a67f/test/strings/expected.log).
`conformance-voxel-unicode` exercises these and supplementary-plane and malformed-byte
cases across selected Magnolia backends. Malformed-byte handling is Magnolia's
defined fallback, not a Voxel compatibility claim. Length and single-index
lookups scan without allocating a full boundary list; substring currently
builds one. The indexing helper does not normalize or segment graphemes.

For a native end-to-end smoke test (transpile, execute the generated Oak in a
fresh Magnolia process, and compare output), run from the repository root:

```sh
magnolia --no-hints tools/voxel/smoke.oak
```

The fixture checks the documented list-alias divergence as well as function,
loop, method and syscall handling. It is not a Voxel conformance suite.
