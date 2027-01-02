---
title: Macros, comprehensions, and foreign inputs
origin: magnolia
author: SpcFORK
date: 2026-11-26T12:00:00Z
---

Magnolia now has experimental compile-time macros, built-in comprehensions,
and a filetype-first way to read foreign data. These features build on the
existing Magnolia runtime and libraries; they are not sandboxes.

## Macros

A macro declaration uses `mc` and is expanded before execution or building.
For example, this macro returns Magnolia source for a constant:

```oak
mc twice(n) string(n * 2)
answer := twice(21) // 42
```

Named arguments are evaluated during expansion. A positional `_` receives no
value; use `__macroArgAst(index)` to work with the original argument syntax,
or `__macroArgsAst()` for the full list. Macros can return source or an AST
node. Macro execution can have side effects, and collision handling is
limited rather than fully hygienic. Calls are matched by bare name, not lexical
binding. `VirtualToken` provides reusable AST constructors for macro authors; pass source tokens explicitly when location metadata matters. See the [macro guide](https://github.com/SpcFORK/magnolia/blob/main/docs/syntax-macros.md) and [examples](https://github.com/SpcFORK/magnolia/tree/main/samples).

## Comprehensions

`comprehend` is built in; no import is needed:

```oak
evens := comprehend(:array, n, [1, 2, 3, 4], n % 2 = 0, n * n)
// [4, 16]
```

The array form traverses a shallow snapshot of a list. Object, entity,
instance, and low-level forms are also available; entities are plain data,
not automatically registered in an ECS. Invalid inputs can return an error
value. See the [comprehension guide](https://github.com/SpcFORK/magnolia/blob/main/docs/comprehensions.md) for evaluation order and supported forms.

## Foreign inputs

Use a literal filetype and a path, optionally supplying a VFS before the path:

```oak
config := foreign(:json, 'settings.json')
if config.type = :ok -> print(string(config.value.port))

vfs := import('Virtual').createVirtualFS({ 'settings.json': '{"port":8080}' })
settings := foreign(:json, vfs, 'settings.json')
raw := foreign(:bytes, vfs, 'settings.json')
```

Text and bytes, JSON, CSV, INI, TOML, YAML, XML, MessagePack, and a limited
indexed-color PNG decoder are supported. For other filetypes, read `:bytes` and choose a decoder. The `:java` and `:class` forms use a bounded JVM subset,
not a full Java runtime; `:native` exposes an unsafe machine-word ABI, not a
typed or portable FFI. Files are read at runtime, not embedded at expansion.

Host reads are capped at 1 MiB; a custom VFS must limit its own allocation,
because its result is checked after reading. The existing parsers may accept
unsupported or malformed input, and PNG support is limited to bounded,
non-interlaced indexed-color images. These interfaces are not a security
boundary. The [foreign inputs guide](https://github.com/SpcFORK/magnolia/blob/main/docs/foreign-imports.md) describes result values, backend differences, and all restrictions.

## In the libraries

The array comprehension runtime has a fast path for generated, unfiltered
projections while preserving its snapshot and callback semantics. GUI color
channel extraction uses an internal compile-time macro, and the bounded host
reader used by `foreign` uses file size only as a read-size hint. General
library reads have not been silently converted to `foreign`: its size limit,
validation and result wrapper would change their contracts. See the [library optimization review](https://github.com/SpcFORK/magnolia/blob/main/docs/library-optimization.md) for tradeoffs and reproducible microbenchmarks. Results are workload-dependent, not a general performance guarantee.
