# Standard macros: a practical guide

Magnolia supplies syntactic forms for collections, data access and control
flow. This page is a starting point; the linked references specify every mode,
error shape and backend limitation. Run the checked example from the repository
root with either runtime:

```sh
magnolia --no-hints samples/std-macros-guide.oak
magnolia --no-hints -b samples/std-macros-guide.oak
# [[4, 16], 10, 'ready', 'used item', ['item'], 42, 42]
```

## Choosing a form

| Form | When to use it | Full reference |
| --- | --- | --- |
| `comprehend(:array, x, xs, filter, value)` | Filter and project a list | [Collections, buffers, entity, low-level forms](comprehensions.md) |
| `comprehend(:reduce, acc, x, xs, initial, step)` | Left-to-right fold over a shallow snapshot | [Fold and scan](comprehensions.md) |
| `comprehend(:some, x, xs, predicate)` | Short-circuit query after snapshotting | [Queries](comprehensions.md) |
| `match(value, cases, fallback)` | Choose from literal-key cases, evaluating only the selected body | [Control forms](builtin-macros.md) |
| `validate(value, schema)` | Shallow, result-valued record validation | [Validation](builtin-macros.md) |
| `let_value(value, name, body)` | Bind one evaluated value in a scoped expression | [Scoped forms](builtin-macros.md) |
| `if_present(value, name, present, missing)` | Branch lazily on null without rejecting other falsy values | [Scoped forms](builtin-macros.md) |
| `tap_value(value, name, body)` | Run a side effect and return the original value | [Scoped forms](builtin-macros.md) |
| `recover_result(result, name, body)` | Recover from an error value while preserving an ok result | [Scoped forms](builtin-macros.md) |
| `guard(result, name, body)` | Continue only for an `:ok` result | [Guard](builtin-macros.md) |
| `with_resource(result, name, body, cleanup)` | Cleanup after a body returns normally | [Resource lifetime](builtin-macros.md) |
| `state_machine(initial, states, transitions)` | Validate a literal transition table | [State machines](builtin-macros.md) |
| `binary_layout(fields)` | Validate a literal fixed unsigned layout | [Binary layouts](builtin-macros.md) |
| `target_if(:web, yes, no)` | Select a backend branch at expansion, dropping the other | [Targets and platforms](builtin-macros.md#targets-and-platforms) |
| `platform_if(:windows, yes, no)` | Select by the running program's OS | [Targets and platforms](builtin-macros.md#targets-and-platforms) |
| `class_fields(reserved, fields)` | Use the existing class-field lowering explicitly | [Class fields and object chains](builtin-macros.md#explicit-class-fields-and-object-chains) |
| `object_chain(base, pairs)` | Build arbitrary chained object assignments | [Class fields and object chains](builtin-macros.md#explicit-class-fields-and-object-chains) |
| `foreign(:json, path)` or `foreign(:json, vfs, path)` | Read and parse an explicitly typed input at runtime | [Foreign inputs and safety](foreign-imports.md) |
| `mc name(args) body` | Generate one expression from compile-time values or caller syntax | [User-defined syntax macros](syntax-macros.md) |

Other `comprehend` modes include indexed arrays, equal-length zip, flat-map,
scan, object construction, buffer operations and queries, entity/instance,
case/block/repeat, and direct operator/call forms. They have different arities
and contracts; consult the reference rather than assuming they are aliases for
`std.map` or ordinary loops.

## A collection and a result pipeline

```oak
numbers := [1, 2, 3, 4]
squares := comprehend(:array, n, numbers, n % 2 = 0, n * n) // [4, 16]
total := comprehend(:reduce, acc, n, numbers, 0, acc + n) // 10

checked := validate({ name: 'Ada', level: 2 }, {
    name: [:string, :required]
    level: [:int, :required, [:min, 1]]
})
label := guard(checked, user, match(user.level, [[1, 'new'], [2, 'ready']], 'other'))
```

Only `true` selects a comprehension item. The list is shallow-snapshotted
before callbacks, so mutation semantics differ from operations that visit a live
list. `validate` returns a result object; `guard` propagates an error unchanged
and returns the body value, not an automatic `:ok` wrapper. Neither is a deep
validator. Check actual error results before using `.value`.

## Your own macros

```oak
mc addTwo(_) {
    ast := import('VirtualToken')
    ast.BinaryNode(:plus, __macroArgAst(0), ast.IntNode(2))
}
n := 40
answer := addTwo(n) // generated expression n + 2
```

For scoped binding in both AST-building macro bodies and runtime expressions,
run `samples/macro-bindings.oak`. For a bounded timeline combining `:zip`,
`:scan`, indexed projections, queries and `binary_layout`, run
`samples/advanced-macro-timeline.oak`; its
limits and companion app/GUI examples are described in
[advanced scene ablation](advanced-scene-ablation.md).

`mc` declarations are top-level and module-local. A named parameter is evaluated
in the compile-time Virtual VM, so it cannot read ordinary runtime variables.
A `_` parameter is not evaluated: use `__macroArgAst(index)` to borrow the
original argument's syntax. `__macroArgsAst()` exposes all argument nodes.
Return a single AST expression, a string parsing to one expression, or an
error. Do not mutate borrowed nodes, duplicate effectful syntax unintentionally,
or assume automatic hygiene. Macro calls with spread arguments are rejected.
Declarations do not become exported runtime functions.

Built-in forms can also be used **inside an `mc` body**. Their syntax is
expanded when the declaration is prepared; generated expressions run later in
Virtual, with the macro's compile-time parameter values:

```oak
mc sumPair(n) {
    xs := comprehend(:array, x, [n, n + 1], true, x * 2)
    string(xs.0 + xs.1)
}
answer := sumPair(10) // expands to 42
```

Only built-in forms are expanded inside bodies, not user/API macro calls. A
name overridden by a declared or registered macro remains an ordinary Virtual
call in bodies. Built-ins match bare calls syntactically, not by lexical scope:
rename a same-named local function or use a property call. An invalid built-in
form in a macro body is reported even if the macro is never called. Compile-time
code is **not** a sandbox: a `foreign` call in a macro body performs its file
read or native operation when the macro runs during expansion, even though the
`foreign` rewrite itself does not read files. Only run trusted macro code.
For dynamically evaluated macros in generated Go or JS bundles, include helper
libraries needed by the generated body (such as
`comprehensions` and `builtin-control`) when they are not otherwise statically
referenced: `magnolia build --include comprehensions,builtin-control ...`.
Bundles contain compiled modules, not the original Oak source; runtime library
introspection can expose a placeholder rather than reusable source text.

## Expansion versus execution cost

Macro expansion runs while loading/evaluating source and when bundling. It can
load parser, AST and Virtual modules, walk and render syntax, and parse returned
source. A macro call that disappears at runtime can still add substantial
startup time; a generated comprehension can also allocate snapshots and call
closures on every execution. Low-level forms often produce the underlying
ordinary operation instead. Benchmark cold process startup, expansion and the
actual hot call site separately, with representative sizes and both runtimes;
check mutation, evaluation order, errors and generated targets before replacing
existing library code. A syntactic migration is not automatically an
optimization. See [library optimization measurements](library-optimization.md).

## Related guides

- [GUI and retained UI walkthrough](gui-ui-guide.md)
- [Library inventory](library-index.md)
- [Syntax macro API and VirtualToken constructors](syntax-macros.md)
