# Comprehensions and entity construction

`comprehend` is a built-in macro for constructing arrays, objects, component
records and class instances. No declaration or import is needed:

```oak
numbers := [1, 2, 3, 4]
evens := comprehend(:array, n, numbers, n % 2 = 0, n * n)
```

Its arguments are preserved as syntax during expansion, rather than evaluated
at compile time. Generated array and object comprehensions call the
`comprehensions` runtime module. Run the complete example with
`magnolia samples/comprehensions.oak`. Pair it with the [built-in control and data macros](builtin-macros.md) for validation, branching and structured result handling.

## Array

```oak
numbers := [1, 2, 3, 4]
result := comprehend(:array, n, numbers, n % 2 = 0, n * n)
// [4, 16]
```

Form: `comprehend(:array, binder, source, filter, value)`. `binder` must be a
bare identifier. It is bound separately inside the filter and value expression;
other names can be captured from the surrounding scope. The source must be a
list. Its expression is evaluated once and a **shallow snapshot** of its
contents is traversed in order. Each filter runs once per item; only the
boolean value `true` selects an item. The value expression runs once per
selected item. The result is a new list. Comprehensions can be nested:

```oak
pairs := comprehend(:array, x, [1, 2], true,
    comprehend(:array, y, [3, 4], true, { x: x, y: y }))
```

## Object and records

```oak
byId := comprehend(:object, user, users, user.active,
    string(user.id), { name: user.name, tags: ['active'] })
```

Form: `comprehend(:object, binder, source, filter, key, value)`. Evaluation
order for each selected item is filter, key, then value. Keys must be strings;
`'__proto__'` is rejected because it is not portable across object hosts.
Duplicate keys keep the last value. The source must be a list, and is
snapshotted as above. Oak's normal object assignment semantics apply to values
such as `_`. Array projections can also construct plain objects or nested
arrays, as shown in the example above.

A non-list source or invalid object key produces an error **value** with
`type: :error` and `kind: :comprehension`; it does not throw. Processing stops
at the first invalid key, so its value expression and later filters do not run.
Previous side effects are not rolled back.

## Entities and classes

```oak
monster := comprehend(:entity, 'monster-1', {
    position: { x: 3, y: 4 }
    health: { hp: 50 }
})
// { id: 'monster-1', components: { ... } }

cs Player(name, hp) { { name: name, hp: hp } }
hero := comprehend(:instance, Player, ['Ada', 100])
```

`:entity` constructs a plain `{ id, components }` record and evaluates each
argument once. It does not validate the components or register the record in
an ECS world. Supply whatever component representation your application uses.
`:instance` calls the supplied constructor with the expressions in a **literal
argument list**; the constructor and each argument evaluate once, using normal
Oak call semantics. It works with classes and other callable constructors.

## Low-level expressions

These forms expand directly to ordinary Magnolia expressions. They do not add
an abstraction layer or create temporary variables; their operands are inserted
once. Operators and calls retain the semantics of the selected backend.

```oak
mask := comprehend(:binary, :and, flags, 255) // flags & 255
inverted := comprehend(:unary, :tilde, mask) // ~mask
length := comprehend(:builtin, :len, [items]) // len(items)
bytes := comprehend(:builtin, :bits, [[65, 66]])
field := comprehend(:get, record, key)         // record.(key)
comprehend(:set, record.field, 7)              // record.field <- 7
comprehend(:local, count, 3)                   // count := 3
value := comprehend(:if, count > 1, 'yes', 'no')
result := comprehend(:call, handler, [value]) // handler(value)
```

- `:binary` requires a literal operator atom: `:plus`, `:minus`, `:times`,
  `:divide`, `:modulus`, `:power`, `:and`, `:or`, `:xor`, `:rshift`,
  `:pushArrow`, `:eq`, `:deepEq`, `:neq`, `:less`, `:greater`, `:leq`, or
  `:geq`. `:pushArrow` is Oak's `<<`: a left shift for integers and an append
  for supported collections. `:unary` accepts `:minus`, `:exclam`, or `:tilde`.
- `:get` uses a computed key. `:set` accepts an identifier or property access;
  `:local` accepts an identifier. These use normal Oak assignment and scoping
  rules. `:if` selects the first expression when its condition equals `true`;
  otherwise it selects the second. Only the selected branch runs.
- `:call` accepts a callee expression and a literal list of argument
  expressions. `:instance` is an alias for constructor calls.
- `:builtin` accepts a literal builtin-name atom and literal argument list. The
  supported names are `type`, `len`, `keys`, `int`, `float`, `string`, `atom`,
  `char`, `codepoint`, `name`, `csof`, `bits`, `addr`, `pointer`, `memread`,
  `memwrite`, `buf`, `bufget`, `bufset`, `buflen`, `sysproc`, `syscall`,
  `utf16`, `print`, `time`, `nanotime`, `rand`, `srand`, `sin`, `cos`, `tan`,
  `asin`, `acos`, `atan`, `pow`, and `log`. For another callable, use `:call`.
  The emitted name is resolved normally and can be shadowed by a local binding.
  Arity, types, backend availability and host permissions remain those of the
  underlying callable; the macro does not implement or sandbox these operations.

**Unsafe operations:** raw pointers, memory access and foreign calls can crash
the process or corrupt memory. They are platform-dependent, and some generated
or browser backends have unavailable stubs. The macro merely emits the existing
call; it does not make these operations safe or portable. See [go.md](go.md) and
[spec.md](spec.md). `samples/comprehend-low-level.oak` demonstrates portable
operations; no raw memory or foreign call is executed by the example.

## Optimization

Macro-free modules are scanned without cloning their AST when no registered or
built-in call is present. An array comprehension with a literal `true` filter
uses a mapping helper without a per-element filter call; source snapshotting and
projection semantics remain the same. Other filters are not assumed pure and
are evaluated normally. Low-level forms emit their underlying operations
without a runtime macro call.

For a quick local measurement, run
`magnolia --no-hints tools/bench-comprehensions.oak` from the repository root.
On one Linux run, interleaved measurements of ten macro-free passes over
`lib/collections.oak` had medians of about 535 ms before and 129 ms after;
a 10,000-element literal-true array comprehension had medians of about 76 ms
and 61 ms respectively. These are small, noisy local samples, not cross-platform
performance guarantees. No general macro, stack-safety, or allocation guarantee
is implied.

## Limitations

- Invalid modes, arity, binders and instance argument syntax produce expansion
  errors. Macro-call spread arguments are unsupported. The builtin checks arity
  before evaluating any arguments.
- Expansion matches bare calls named `comprehend` syntactically; it is not
  scope-aware. Such calls are reserved for the builtin even if a local function
  has that name; property calls like `object.comprehend(...)` are unaffected.
  An explicit `mc comprehend(...)` declaration (including the former preamble)
  or a macro registered through the Virtual API overrides the builtin in its
  context. The generated `import` uses the normal builtin, so do not shadow it.
- A binder intentionally shadows the same name in filter and projection
  expressions. Like other `mc` macros, this is not a general hygienic system.
- The runtime helpers invoke callbacks and use `std.each`; this macro does not
  guarantee stack-safe iteration on every backend.
- Dynamic Virtual evaluation supports simple class constructors, but Virtual
  is not a complete class implementation: tree-walk rejects class parents
  and static members, and Virtual bytecode does not implement their semantics.
- In a generated JS app that *dynamically* evaluates source containing this
  declaration, include the `comprehensions` library in the bundle if it is not
  otherwise referenced (for example `--include comprehensions`).
