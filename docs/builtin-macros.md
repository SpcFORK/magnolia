# Built-in control and data macros

These forms complement [`comprehend`](comprehensions.md). They are syntax
rewrites, not ordinary functions: write a **bare call**, with no import or `mc`
declaration. Run `magnolia --no-hints samples/builtin-macros.oak` for an
executable example. Interpreter, bytecode, and selected builder/Virtual paths
are covered by `builtin_control_internal_test.go` and
`test/builtin-bindings.test.oak`; backend coverage is not a guarantee for
every target or host. The binding-form fixture passes tree, bytecode, generated
JavaScript, Go and C, and the user-macro integration exercises dynamic Virtual
macro bodies in generated JavaScript and Go.

**Compatibility:** `match`, `validate`, `guard`, `with_resource`,
`state_machine`, `binary_layout`, `let_value`, `if_present`, `tap_value`, and
`recover_result` are reserved as bare call names in
macro-processed source. Matching is syntactic, not scope-aware: a local
function with one of those names does not suppress the built-in. Rename it or
call it as a property (for example `obj.match(...)`). An explicitly declared
`mc` or registered API macro overrides the corresponding built-in in its own
macro context. Property calls are not expanded. Spread arguments are rejected.
Expansion and scope limitations also apply; see [syntax macros](syntax-macros.md).

## Scoped values, nulls and result recovery

These forms accept an identifier other than `_` as their binder. The input is
always evaluated exactly once, before the generated body closure. The binder
shadows the same name only inside its body. They are expressions, not implicit
returns or exception handlers. The same forms may be used in an `mc` body:
see `samples/macro-bindings.oak` for both AST construction and runtime use.

- `let_value(value, name, body)` evaluates the body once with `name` bound to
  the value and returns the body's result. It is useful for naming an expensive
  or side-effecting expression without leaking the binding into surrounding
  scope. It does not copy mutable objects.
- `if_present(value, name, present, missing)` tests the **type** of the value:
  only null (`?`) selects `missing`. False, zero, empty strings and the empty
  value (`_`) select `present`. Only the chosen expression executes; the
  binder exists only in `present`.
- `tap_value(value, name, body)` evaluates `body` once, discards its result,
  and returns the original value. A mutable value can be changed by the body;
  this is not a snapshot or rollback mechanism.
- `recover_result(result, name, body)` accepts `{type: :ok, ...}` or
  `{type: :error, ...}`. It returns an `:ok` result unchanged, or binds the
  entire error object to `name` and returns `body` as-is for `:error`. Other
  values return a validation error. It does not catch runtime exceptions.

```oak
value := let_value(readValue(), item, item * 2)
label := if_present(value, n, string(n), 'missing')
logged := tap_value(label, text, log << text)
result := recover_result({type: :error, message: 'bad'}, err, err.message)
```

A macro author can use the same scoped helper to name a caller AST without
re-evaluating or duplicating the caller's expression:

```oak
mc plusOne(_) let_value(__macroArgAst(0), node,
    import('VirtualToken').BinaryNode(:plus, node, import('VirtualToken').IntNode(1)))
```

The input AST above is inserted exactly once; built-ins do not make user macros
hygienic or safe to run on untrusted source. As with other Virtual calls, a
standalone Virtual-bytecode evaluation whose final result is `_` may be
returned as null at the outer API boundary; tests of empty values inside the
program are distinct from that boundary behavior.

## `match(value, cases, default)`

```oak
label := match(event.type, [
    [:click, 'Clicked']
    [:close, 'Closing']
], 'Other')
```

`cases` must be a literal list of up to 128 `[literal, expression]` pairs;
patterns are scalar string, number, atom, boolean or null literals. The value
is evaluated once. Cases are tested in order using ordinary `=` equality;
only the first matching expression runs, otherwise only the default runs.
Duplicate patterns are allowed and the first wins. This is not destructuring,
exhaustiveness checking, or a pattern-matching type system.

## `validate(value, schema)`

```oak
result := validate({ name: 'Ada', health: 75 }, {
    name: [:string, :required]
    health: [:int, :required, [:min, 0], [:max, 100]]
    level: [:int, [:default, 1]]
})
// :ok -> result.value; :error -> result.error
```

Both expressions run once; schema rules are validated **at runtime**. The
value and schema must be objects. Each schema field contains a rule list with
exactly one of `:string`, `:int`, `:float`, `:bool`, `:list`, `:object`, or
`:atom`. Fields are optional unless marked `:required`. A `[:default, value]`
adds a missing optional field; it cannot be combined with `:required`. `:min`
and `:max` use numeric values and only apply to `:int` or `:float` fields.
Defaults must satisfy the field's other rules. Unknown, repeated or conflicting
rules are errors. The result is `{type: :ok, value: ...}` with a **shallow**
copy, preserving extra fields (`__proto__` is rejected in the record or schema), or `{type: :error, kind: :validation, error: ...}`
for the first failure. Object-key iteration order does not define which error
comes first. This is not a deep copy, coercion system, nested schema engine, or
security boundary.

## `guard(result, binder, body)`

```oak
entity := guard(result, player, comprehend(:entity, player.name, {
    health: { hp: player.health }
}))
```

Evaluate `result` once. If it is `{type: :error, ...}`, return it unchanged;
if it is `{type: :ok, value: ...}`, evaluate `body` with `binder` bound to
`value` and return the body's value as-is. The binder must be an identifier
other than `_`. Other result shapes return a validation error. This is a
scoped expression, **not** an implicit return from the enclosing function.

## `with_resource(acquisition, binder, body, cleanup)`

```oak
result := with_resource(openConnection(), connection,
    connection.readMessage(),
    connection.close())
```

The acquisition must return an `:ok`/`:error` result. An error is returned
unchanged and neither body nor cleanup runs. On success, the body runs, then
cleanup runs exactly once with the acquired value; the body's result is
returned even if it is an error value. The cleanup's return value is ignored.
The binder is local to each expression.

**Important:** this only guarantees cleanup after an ordinary body return,
including returned error values. Magnolia runtime exceptions, process exit,
crashes, or nontermination are not caught by this macro; cleanup may not run.
Do not use it as a substitute for exception-safe resource management or an OS
lifetime guarantee.

## `state_machine(initial, states, transitions)`

```oak
door := state_machine('closed', ['closed', 'open'], [
    ['closed', 'open', 'open']
    ['open', 'close', 'closed']
])
door.step(door.initial, 'open') // 'open'
```

All arguments must be literals. Expansion validates 1–64 unique, nonempty
string states, a declared initial state, and at most 256 `[from, event, to]`
triples with nonempty string events, declared endpoints and no repeated
`[from, event]` pair. Invalid input aborts expansion. `step` is pure with
respect to machine state and returns the original state when no transition
matches. It is not an event queue, scheduler, reachability checker, or
concurrent state machine.

## `binary_layout(fields)`

```oak
header := binary_layout([
    ['version', :u8]
    ['length', :u16, :little_endian]
    ['count', :u32, :big_endian]
])
encoded := header.encode({ version: 1, length: 16, count: 2 })
decoded := header.decode(encoded.value)
```

The literal field list contains 1–64 unique, nonempty string names. `:u8`
needs no byte order; `:u16` and `:u32` require `:little_endian` or
`:big_endian`. `__proto__` is rejected for cross-host safety. Invalid layouts
abort expansion. `size` is the fixed byte count. `encode` returns an `:ok`
result containing a binary string (view bytes with `bits(result.value)`) or an
error for a missing, non-integer, negative, or out-of-range field. `decode`
requires a binary string of **exactly** that size and returns an `:ok` record
or error. Extra record fields are ignored. Signed fields, variable lengths,
streaming and padding are not implemented.
