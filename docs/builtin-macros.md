# Built-in control and data macros

These forms complement [`comprehend`](comprehensions.md). They are syntax
rewrites, not ordinary functions: write a **bare call**, with no import or `mc`
declaration. Run `magnolia --no-hints samples/builtin-macros.oak` for an
executable example. Interpreter, bytecode, and selected builder/Virtual paths
are covered by `builtin_control_test.go`; backend coverage is not a guarantee
for every target or host.

**Compatibility:** `match`, `validate`, `guard`, `with_resource`,
`state_machine`, and `binary_layout` are now reserved as bare call names in
macro-processed source. Matching is syntactic, not scope-aware: a local
function with one of those names does not suppress the built-in. Rename it or
call it as a property (for example `obj.match(...)`). An explicitly declared
`mc` or registered API macro overrides the corresponding built-in in its own
macro context. Property calls are not expanded. Spread arguments are rejected.
Expansion and scope limitations also apply; see [syntax macros](syntax-macros.md).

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
