# Syntax Macros (syntax-macros)

## Overview

`syntax-macros` provides an AST macro expansion pass for Oak with optional, limited name-collision handling. A macro is a function that receives raw AST nodes as arguments and returns a transformed AST node. Macros are expanded recursively before evaluation or code generation.

## Import

```oak
macros := import('syntax-macros')
{ Macro: Macro, macro?: macro?, expandMacros: expandMacros } := import('syntax-macros')
```

## Types

### `Macro(expand)`

Wraps `expand` into a macro descriptor object. `expand` must be a function with the signature `fn(args, callNode, macros)` that returns an AST node.

- `args` — list of AST nodes passed to the macro call site.
- `callNode` — the full `:fnCall` AST node at the call site.
- `macros` — the current macro map (allows macros to call other macros).

```oak
// A macro that swaps two arguments
SwapArgs := Macro(fn(args, _, _) {
    type: :fnCall
    tok: args.(0).tok
    function: args.(0).function
    args: [args.(1), args.(0)]
    restArg: ?
})
```

## Functions

### `macro?(x)`

Returns `true` when `x` is a descriptor created by `Macro(...)`.

```oak
macro?(Macro(fn(args, _, _) args.(0)))  // => true
macro?('not a macro')                   // => false
```

### `expandMacros(ast, macros?)`

Walks `ast` (a list of top-level AST nodes or a single node) and replaces every `:fnCall` whose function identifier matches a key in the `macros` map with the node returned by the macro's `expand` function. Expansion is applied recursively so macros may produce nodes that contain further macro calls.

`macros` defaults to `{}` when omitted (no-op pass).

Returns the fully expanded AST (a list when given a list, a node when given a node), or an error object as described below.

```oak
macroMap := {
    'double': Macro(fn(args, call, _) {
        // replace double(x) with x + x
        {
            type: :binary
            tok: call.tok
            op: :plus
            left: args.(0)
            right: args.(0)
        }
    })
}

syntax := import('syntax')
ast := syntax.parse('double(5)')
expanded := expandMacros(ast, macroMap)
// expanded represents `5 + 5`
```

**Non-call nodes** (`:list`, `:object`, `:function`, `:class`, `:block`, `:assignment`, `:propertyAccess`, `:unary`, `:binary`, `:ifExpr`, `:ifBranch`) are recursed into, subject to the expansion limits below.

## Errors and limits

A macro must return **one node**, not a list. `expandMacros` and
`parseWithMacros` return an error object (`type: :error`, with an `error`
message) on an invalid top-level return, a macro-supplied error, or after 64
nested expansions or 4,096 expansions in one pass. Callers must check the
result before rendering or evaluating it. These limits bound recursive
rewrites, **not** time spent inside an expander, AST size, or ordinary AST
nesting. The return check verifies only the root node kind, not child structure or fields; macro
authors must construct well-formed nodes.

Expansion matches bare function identifiers syntactically, not by scope or
binding resolution. It does not expand property calls or provide full AST
coverage. Macro execution is compile-time code, not a security sandbox.

## Optional, limited hygiene

Setting `descriptor.hygienic <- true` requests a best-effort rename of
introduced local bindings and function parameters when they collide with
identifiers in call arguments. Original argument nodes reused by identity are
left untouched, and literal identifier property/object keys are not renamed.
Cloning an argument before returning it loses that identity protection.

This is **not scope-aware hygiene**: shadowed bindings and free names can be
renamed incorrectly; generated names can collide with surrounding names that
are not visible in the call arguments or expansion; named function bindings
and all language constructs are not covered. Do not rely on this for capture
avoidance in general. Build-time `mc` declarations do not enable this
option automatically. Prefer ordinary functions where AST rewriting is not
needed.

## `mc` declarations

```oak
mc twice(n) string(n * 2)
print(string(twice(6))) // prints 12
```

`mc` is a reserved keyword; a name and parenthesized parameter list are
required. Declarations are allowed only at module top level and duplicate
macro names are rejected. They are not runtime functions or exports. Ordinary
functions named `macro_*` are ordinary functions and are never discovered as
macros. The interpreter and bytecode VM expand each source unit before running
it; declarations persist across evaluations in the same context (including
the REPL), and can be replaced by a later declaration. Imported modules have
separate macro contexts. Expansion failures leave earlier declarations intact.

The builder and source-evaluating runtimes discover top-level `mc name(args)
body` declarations in the same module, execute them in Virtual before the
program runs, replace matching calls, and remove the declarations from the
runtime program. The Oak Virtual interpreter and its bytecode VM use the same
pass; registered API macros and `mc` declarations participate in one pass. Macro bodies are not themselves rewritten by
the expansion pass; compile-time calls inside them execute normally in Virtual. Parameters receive values evaluated at build
time, so use literals and supported pure expressions rather than runtime
variables for named parameters. A positional `_` parameter is different: its
argument is not evaluated at expansion time and its syntax is available as
`__macroArgAst(i)` (indices are zero-based). The macro decides whether and
where that syntax runs in the expanded program. Extra arguments and named rest
arguments are still evaluated eagerly. Spread arguments at macro call sites
are rejected.

For example `mc identity(_) __macroArgAst(0)` can expand `identity(x + 1)`
even when `x` exists only at runtime. Reusing an argument AST twice also runs
its expression twice: the author must avoid duplicated side effects and name
capture. Macros remove their own runtime calls, but do not make recursion
stack-safe; use iteration, a trampoline, or backend-supported tail calls for
that. Inlining also omits the macro from runtime stack traces. The `errors`
library uses a private macro only on local identifiers to inline its internal
error predicate; the public `errors.err?` function remains available. The function may
return source text that parses to exactly one AST node, one AST node directly,
or an error object. Invalid results and recursive expansion errors stop
execution or abort the build. The macro VM supplies a small set of builtins;
standard-library imports can be used inside macro bodies. Top-level runtime
bindings are not available to the macro VM. This remains experimental, not a
general compile-time Oak environment.

Native source evaluation currently renders the expanded AST back to Oak before
feeding the engine parser. Consequently diagnostic source positions can point
to generated text, and full source-to-source fidelity is not yet guaranteed.
This implementation does not establish parity for every backend or platform;
`--native` in particular remains experimental and has independent codegen
limitations. `mc` is a reserved word, so existing variables named `mc` need to
be renamed.

The built-in control and data forms are documented in [built-in macros](builtin-macros.md), including their name-reservation and cleanup limitations.

The built-in `comprehend(...)` macro needs no declaration. For array/object
comprehensions and entity construction, see [comprehensions](comprehensions.md).

`__macroArgsAst()` returns the list of raw call-site argument nodes inside a
macro body; do not mutate borrowed nodes. It does not change which parameters
are evaluated at expansion time.

For a validated state-machine generator and further stress-test ideas, see
[advanced macro experiments](advanced-macro-experiments.md).

For a bounded schema generator see `samples/macro-schema.oak`:

```sh
./magnolia build --entry samples/macro-schema.oak --output /tmp/schema.oak
./magnolia --no-hints /tmp/schema.oak
# [true, true, false, false, false, false]
```

It generates a function validating integer `x` and `y` fields within fixed
compile-time bounds. This is an example, not a general-purpose schema system;
a normal function would be simpler for most validation tasks.


### Record-schema example

`samples/macro-record-schema.oak` expands a literal list of
`[name, minimum, maximum]` specifications into a single-argument validation
function. It supports one to sixteen required integer fields, inclusive bounds,
and names of 1–64 lowercase ASCII letters, digits, or underscores. It permits
extra object fields; repeated specifications for a name all apply. Other
input shapes, invalid names, and reversed or non-integer bounds abort the
build. The name restriction prevents field names from injecting source code.

```sh
./magnolia build --entry samples/macro-record-schema.oak --output /tmp/record.oak
./magnolia --no-hints /tmp/record.oak
# [true, false, false, false, false]
./magnolia build --web --entry samples/macro-record-schema.oak --output /tmp/record.js
node /tmp/record.js
```

This is a same-module example, not a reusable imported schema library. No
production module has been converted to it.

### Foreign inputs

The builtin `foreign` macro uses a literal filetype, for example
`foreign(:json, path)` or `foreign(:json, vfs, path)`, and also offers bounded
`:java`/`:class` and unsafe `:native` adapters. See
[foreign inputs and their limits](foreign-imports.md).

### Constructing syntax nodes

`VirtualToken` supplies constructors such as `IdentifierNode`, `IntNode`,
`BinaryNode`, `FnCallNode`, `FunctionNode`, `BlockNode` and `objectEntry`.
`ImportMemberNode(moduleName, memberName)` constructs a fresh
`import(moduleName).memberName` AST; it does not cache or share nodes.
For example, an `mc` body can import the module inside the macro (module
runtime bindings are not captured by the compile-time VM):

```oak
mc addTwo(_) {
    ast := import('VirtualToken')
    ast.BinaryNode(:plus, __macroArgAst(0), ast.IntNode(2))
}
```

Constructor arguments, including borrowed caller expressions, are not deep
cloned; avoid mutating them unless that is intended. Optional token arguments
provide source metadata; when omitted, the generated node's `tok` is `?`, so
it does not gain an accurate source location automatically. The generic
`node(type, tok, fields)` remains available for other layouts, including fields
such as `local?` or `decls` that not every constructor supplies. These
constructors make node shapes easier to maintain but do not add hygiene or
validate a complete tree. The comprehension and foreign expanders and the
internal GUI/error macros and the builder’s module wrapper use them; specialized AST structures elsewhere may
still require fields and positions that these constructors do not supply.
