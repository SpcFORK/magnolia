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
`magnolia samples/comprehensions.oak`. Pair it with the [built-in control and data macros](builtin-macros.md) for validation, branching and structured result handling. For a walkthrough that includes using built-in forms inside `mc` bodies, see the [standard macros guide](std-macros-guide.md).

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

## Indexed arrays, zip and flat-map

```oak
positions := comprehend(:array_indexed, i, x, [10, 20, 30], x >= 20, [i, x])
// [[1, 20], [2, 30]]
sums := comprehend(:zip, x, y, [1, 2], [10, 20], true, x + y)
// [11, 22]
expanded := comprehend(:flat_map, x, [1, 2], true, [x, x * 10])
// [1, 10, 2, 20]
```

* `:array_indexed` has the same shallow-snapshot and true-only filtering
  semantics as `:array`. Its index binder refers to the **original** source
  position, including items that are filtered out. The index and value
  binders must be distinct identifiers.
* `:zip` evaluates its left and right source expressions once, in that order.
  Both must be lists of **equal length**; otherwise it returns a
  `:comprehension` error before running filters or projections. After both
  expressions have run, it shallow-snapshots both lists, then visits pairs in
  order. This means side effects of the right source expression can affect
  the left list before snapshotting. Its two binders must be distinct.
* `:flat_map` snapshots its source and concatenates **one level** of each
  selected projection list, in order. Each projection must return a list;
  on the first non-list, it returns a `:comprehension` error and runs no later
  filters or projections. Earlier callback side effects are not rolled back.
  Elements are copied shallowly, so nested objects remain shared.

All three evaluate the filter before the projection for each item, and only
boolean `true` selects it. They eagerly allocate snapshots and results;
`array_indexed` and `zip` also construct an index list. They are not streaming
or allocation-free. Callback exceptions retain normal runtime behavior and
are not converted into these error values. As with `:array`, an error value
returned by a filter is not true, and an error value returned as an indexed or
zip projection is just an output element; `:flat_map` requires a list instead.

## Short-circuit queries

```oak
hasLarge := comprehend(:some, x, [1, 2, 3], x > 2) // true
allPositive := comprehend(:every, x, [1, 2, 3], x > 0) // true
position := comprehend(:find_index, i, x, [10, 20, 30], i > 0 & x >= 20) // 1

bytes := comprehend(:buffer_new, 2)
comprehend(:buffer_set, bytes, 0, 7)
comprehend(:buffer_set, bytes, 1, 9)
hasNine := comprehend(:buffer_some, byte, bytes, byte = 9) // true
allNonzero := comprehend(:buffer_every, byte, bytes, byte != 0) // true
bytePosition := comprehend(:buffer_find_index, i, byte, bytes, i = 1 & byte = 9) // 1
```

`:some` and `:every` take an item binder, source, and predicate. `:find_index`
takes distinct index and item binders, source, and predicate; the index is the
original zero-based position. The corresponding `:buffer_*` forms use the same
signatures but require a managed buffer and provide integer bytes. Each binder
must be an identifier other than `_`; indexed binders must differ. Source
expressions evaluate once. A source of the wrong type returns an error value
with `kind: :comprehension` without running the predicate.

Before any predicate runs, list inputs are shallow-snapshotted and buffer bytes
are copied. Predicates run left-to-right on that snapshot, only `true` matches,
and no further predicate runs once the answer is known. `:some` stops at the
first match; `:every` stops at the first non-match; `:find_index` stops at the
first match and returns its index. A miss returns `-1`. Empty sources return
`false`, `true`, and `-1`, respectively, without calling the predicate.
Mutations of the source during a predicate do not change the visited sequence;
objects in a list remain shared because the snapshot is shallow. Error objects
returned by predicates are not `true` and do not cause implicit error
propagation. Runtime exceptions propagate normally.

Short-circuiting applies to predicates, not snapshot creation: each query
reads and allocates a snapshot of the whole source first. Buffer snapshotting
also builds an index list. These are eager, not streaming or zero-copy; no
stack-safety or performance advantage over library functions is implied.
Concurrent mutation during snapshot creation is not atomic. Standalone
Virtual-Bytecode requires callers to supply managed-buffer builtins through
`opts.globals`, as for the other buffer forms.

## Group by key

```oak
groups := comprehend(:group_by, token, tokens, string(token.type))
// groups contains a list for each string key, with input order preserved
```

The source expression is evaluated once and must be a list. A shallow snapshot
is visited in order; the key expression runs once per item. The runtime uses a
small-bucket scan and, after 16 new buckets, a private validated index for
ordinary keys. Keys affected by JavaScript identifier mangling keep the prior
output-key scan. This is an implementation detail, not a guarantee of speed
or immunity to the existing JS key-mangling collisions. Keys must be
strings other than `__proto__`; an invalid key returns a `:comprehension`
error and suppresses later key calls. Each bucket is a new list containing the
original element references. Empty input returns an empty object. The result is
eager and allocates a snapshot and buckets; object key iteration order is not a
portable contract. Callback side effects before an error are not rolled back.

`:try_reduce` avoids enumerating result keys for ordinary non-null values;
it still checks field presence for null and empty values so missing fields
remain errors. This is an implementation detail, not a general speed guarantee.

## Reduce and scan

```oak
total := comprehend(:reduce, acc, item, [1, 2, 3], 10, acc + item)
// 16
prefixes := comprehend(:scan, acc, item, [1, 2, 3], 10, acc + item)
// [11, 13, 16]
```

Both forms accept distinct accumulator and item binders, a list source, an
initial accumulator expression, and a step expression. They evaluate the
source and initial expression once, in that order, then take a shallow snapshot
of the source. Therefore a mutation of the source by the initial expression is
included in the snapshot; mutations during steps do not change which items are
visited. A non-list source returns a `:comprehension` error **after** both
expressions run, without evaluating a step.

Steps run left to right, each receiving the previous accumulator and the next
item. `:reduce` returns the final accumulator (the initial value on empty
input). `:scan` returns the accumulator after each step, **excluding** the
initial value; its result is empty for empty input. Values such as `?` and `_`
are retained. Scan stores values shallowly: if a step mutates and returns the
same object each time, entries refer to that same object, not historical
copies. Copy it in the step if independent snapshots are needed.

These are eager operations with an input snapshot, not streaming folds.
Returned error objects are ordinary accumulator values, not an implicit abort;
steps can handle them explicitly. Runtime exceptions propagate normally. There
is no implicit early exit, and callback side effects are not rolled back.

## Fail-fast result fold

```oak
sum := comprehend(:try_reduce, acc, item, [1, 2, 3], 0,
    if item < 0 { true -> {type: :error, kind: :negative},
                  _ -> {type: :ok, value: acc + item} })
// {type: :ok, value: 6}
```

`:try_reduce` has the same binders, source/initial evaluation order and
shallow snapshot as `:reduce`, but each step must return an object tagged
`:ok` with a `value` field or an object tagged `:error`. An `:ok` value
(including `?`) becomes the next accumulator. The first error object is
returned unchanged and no later step runs; a malformed result returns a
`:comprehension` error and also stops. An empty input wraps the initial value
in `{type: :ok, value: initial}`. An invalid source is rejected after source
and initial are evaluated, before any step. Step exceptions propagate and prior
side effects are not rolled back. The snapshot is eager, not streaming; the
current implementation visits recursively, so very large lists may hit a
backend's call-stack limits. Use an appropriate explicit loop for such inputs.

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
Collection, buffer, and repeat forms instead use runtime helpers.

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

### Managed buffers

```oak
b := comprehend(:buffer_new, 4)           // buf(4): zeroed managed bytes
comprehend(:buffer_set, b, 0, 65)       // bufset(b, 0, 65), returns b
first := comprehend(:buffer_get, b, 0)  // bufget(b, 0)
size := comprehend(:buffer_len, b)      // buflen(b)

// Select bytes and produce a new, independently allocated buffer.
nonzero := comprehend(:buffer, byte, b, byte != 0, byte)
// The index is the original zero-based input position, even after filtering.
adjusted := comprehend(:buffer_indexed, i, byte, b, i < 3, byte + i)
```

The four fixed-arity operations expand directly to the corresponding `buf`,
`bufget`, `bufset`, or `buflen` call: argument expressions run once in normal
call order, and ordinary shadowing and backend errors apply. They do not add
bounds checks. In particular, generated C's buffer operations do not provide
the native interpreter's bounds/type checking, so validate inputs yourself.

`:buffer` accepts a byte binder, a managed buffer, a filter, and a projection;
`:buffer_indexed` accepts distinct index and byte binders followed by the same
three expressions. The source is evaluated once and all input bytes are
snapshotted **before** callbacks run. For each original index in order, the
filter runs once and only `true` selects it; a selected projection runs once
immediately afterward. Source mutations from callbacks do not change the
snapshot. Selected projections must be integers; otherwise an error value of
`kind: :comprehension` is returned and later callbacks do not run. A non-buffer
source returns the same kind of error. The output is a new `:buf`, with bytes
written using normal `bufset` conversion (integers wrap modulo 256). The input
is not mutated by the helper itself. Empty input and no matches yield a new
zero-length buffer. As with arrays, callbacks may have their own side effects.

The snapshot and selected values are held in temporary lists, so this is not a
zero-copy or streaming operation and may use substantially more memory than
the source buffer. Concurrent mutation of a shared buffer while snapshotting is
not atomic; use appropriate synchronization. Virtual `createStandardVM()`
exposes the four managed-buffer builtins. Standalone `Virtual-Bytecode.run`
requires callers to supply such non-core builtins through `opts.globals`.
The JS backend uses numbers and inherits its safe-integer limitations; behavior
on untested generated targets is not guaranteed.

### Multi-branch and block expressions

```oak
label := comprehend(:case, status, [
    ['ready', 'Ready']
    [nextStatus(), 'Queued']
], 'Other')
value := comprehend(:block, [comprehend(:local, n, 4), n + 3])
```

`:case` requires a literal list of up to 128 `[pattern, expression]` pairs
and an explicit fallback. It emits an ordinary Oak `if`: the subject runs
once, patterns are evaluated in order under Oak's branch matching semantics,
and only the first matching body or fallback runs. Patterns can be expressions,
not only literals; the wildcard `_` is reserved for the final fallback.
An empty case list is permitted. `:block` accepts a literal list of expressions
and emits an ordinary Oak block, preserving its evaluation and scope rules.
Neither form introduces a temporary name; both validate their syntax at macro
expansion time.

`:repeat` provides a counted iteration expression for work such as filling a
buffer:

```oak
b := comprehend(:buffer_new, 4)
comprehend(:repeat, i, 4, comprehend(:buffer_set, b, i, i * 16))
```

The count runs once and must be a non-negative integer, otherwise the result
is a `:comprehension` error. The body runs once for each index from zero up to
but excluding the count; the expression returns the last body's result, or
`?` for zero iterations. The binder is local to the generated callback. There
is no implicit break or exception handling. It uses `std.range`/`std.each`, so
the index list is allocated and large counts can consume significant time and
memory; callers should bound counts, particularly on UI/event threads.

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
`magnolia --no-hints bench/bench-comprehensions.oak` from the repository root.
On one Linux run, interleaved measurements of ten macro-free passes over
`lib/collections.oak` had medians of about 535 ms before and 129 ms after;
a 10,000-element literal-true array comprehension had medians of about 76 ms
and 61 ms respectively. These are small, noisy local samples, not cross-platform
performance guarantees. No general macro, stack-safety, or allocation guarantee
is implied.

## Limitations

- Invalid modes, arity, binders, case/block lists and instance argument syntax
  produce expansion errors. Macro-call spread arguments are unsupported. The builtin checks arity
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
