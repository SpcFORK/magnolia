# Is Magnolia a toy? The evidence (2026-11-26)

An outside assessment (GitHub Copilot) summed Magnolia up as "an ambitious
research/toy language … not yet a serious replacement for Python, JS, Lua,
or Go". It made these specific claims:

1. Lua is smaller and **faster**. JS has a far larger ecosystem.
2. The bytecode VM and native targets are "**less proven**" than Python's
   tooling.
3. **Reliability** and documentation consistency are low.
4. Maturity and adoption are low.

The answer here is work, not argument. Every number below is reproducible
from this repository with the commands at the end. Where a claim is fair,
this doc says so.

## 1. Speed

`bench/compare/run.py`: best of 3, wall clock, run time only. Every cell
is checked against the Python checksum, so a wrong answer cannot post a
time (full table: `bench/compare/RESULTS.md`).

| mode | fib(30) | loop 5M | sieve 2M | map 200k | strbuild 300k | sort 200k |
|---|---:|---:|---:|---:|---:|---:|
| magnolia → C (gcc -O2) | **3** | 11 | 123 | 193 | **52** | **41** |
| magnolia → Go | 8 | 11 | 1575 | 378 | 89 | 188 |
| magnolia → JS (node) | 41 | 207 | 514 | 549 | 147 | 159 |
| magnolia -b (bytecode VM) | 248 | 868 | 1540 | 467 | 174 | 242 |
| magnolia (tree-walk) | 2618 | 7104 | 13286 | 1229 | 575 | 591 |
| Lua 5.4 | 55 | 57 | 157 | 317 | 145 | 78 |
| LuaJIT 2.1 | 6 | 8 | 26 | 69 | 59 | 67 |
| Python 3 | 120 | 514 | 415 | 185 | 72 | 92 |
| Node (hand-written JS) | 43 | 79 | 126 | 191 | 73 | 133 |

(ms)

- **Magnolia → C beats Lua 5.4 on every workload**, often by a wide margin
  (fib 18x, loop 5x). It beats or ties LuaJIT on fib, strbuild and sort.
  The one large gap to LuaJIT is sieve (4.7x).
- Magnolia → C beats CPython everywhere except map, where it is about even.
- Magnolia → JS is about equal to hand-written JS on fib. It stays within
  ~1.2–4x of hand-written JS elsewhere.
- **Fair point:** the *interpreters* are slower than Lua's. The bytecode VM
  is 1.2–15x behind Lua 5.4 and the tree-walker is far behind. In Magnolia,
  the speed path is the compiled targets, not the interpreters.

### What getting here took (this pass)

The first benchmark pass had five broken cells:
- C `map`: TIMEOUT
- C `strbuild`: ERROR
- Go `sieve`: BUILD FAIL
- Go `strbuild`: TIMEOUT
- JS `sort`: WRONG

All of them were real bugs, and all are fixed:

| was | cause | fix |
|---|---|---|
| C `map` TIMEOUT | each key delete did an O(n) shift plus a full rehash | O(1) swap-remove |
| C `strbuild` killed (OOM) | each string `<<` copied the whole buffer and leaked the old one | amortized in-place builder |
| Go `strbuild` TIMEOUT | Go `s + t` copied the whole buffer on every append | amortized builder (data-pointer + length check) |
| Go deep loops crash | Go has no tail calls, so a 20M-deep Oak loop exhausted the 1 GB stack | self-tail-call trampoline |
| sort 21 s (VMs) / WRONG (JS) | Oak-level quicksort over boxed values on every backend | native stable `___sort_by` on every backend, now including C |

## 2. "Less proven" backends: now held to one oracle

`test/conformance/run.sh` runs each program in `test/conformance/` on all five
backends (native tree-walk, bytecode VM, JS, Go, C) and diffs each output
against the native engine's recorded output. `go test -run
TestConformanceCorpus` runs the same corpus in CI.

**Result: 13 cases × 5 backends = 65/65.**

The cases cover aliasing, classes, closures, control flow, deletion, math,
named fns, `_` patterns, shadowing, sorting, strings, object APIs and deep
tail calls.

The matrix is not a formality. In this pass alone it caught these backend
bugs, and every one is fixed:

- **C:**
  - Object `filter` returned `[]`. Both the native fast path and the fused
    `|> filter` loop walked lists only.
  - `f := fn(n) … f(n - 1)` called null, because the closure captured `f`
    before the store.
  - `sort` was unstable.
  - A block-local that re-binds a parameter emitted a duplicate C
    declaration.
  - A code generator null deref (`@intvars`) in module thunks broke builds.
  - The C10 hoist pass moved a fn out of scope although its body read an
    enclosing binding (`x := x + 10`).
- **Go:**
  - A block-local `f := g(f)` read nil instead of the outer `f`.
  - Object subjects crashed the fused-HOF build.
  - The two string and stack issues above.
- **JS:** builtin capture, `keys` arity, and identifier shadowing renames.
- **Bytecode:** `&`/`|` short-circuit semantics.

The behavioural test suite (`test/main.oak`) passes **3237/3237** on both the
tree-walker and the bytecode VM. Six skips are documented: GUI tests need a
display. The Go codegen `go test` group passes too.

Compiled to JavaScript (`make test-js`: one 8.9 MB bundle under Node), the
same suite passes **3225/3240**. Running it end to end for the first time
found and fixed seven real JS backend bugs: a scope-rename bug that made
`md` block quotes loop forever, 32-bit bitwise ops where Oak ints are 64-bit
(`crc32` was wrong), mangled `?`/reserved-word object keys that disagreed
between `o.k?`, `o.(k)` and `keys(o)`, plus `stat`, `wait` and `char` parity.
The 15 that still fail all assert a native host, so they cannot pass
under Node:

- integers above 2^53 (3)
- `context()` correctly reporting `:node` (3)
- goroutines and channels (2)
- worker spawning (3)
- embedded lib sources, pointer slots, and OS/GUI backend detection (4)

## 3. Reliability: latent bugs found by tooling, not by users

`tools/unbound.oak` is a new static checker. It finds unbound names and
references to module members that do not exist. In the libraries, such
mistakes silently evaluate to `?` instead of failing. It found:

- **~76 real unbound-name bugs** in 288 library files.
- **~48 bad module-member references.** Examples: GUI.oak called six
  DWM functions that do not exist. Other code called `std.split`,
  `std.repeat`, `math.floor`, `fs.makeDir` and `fs.renameFile`, none of
  which exist. `windows.oak` and `Linux.oak` re-exported from the wrong
  modules.
- **~20 still-used helpers** that an earlier cleanup commit had deleted.

All of them are fixed, and the libraries, cmd, tools, www and tests now check
clean (0 problems in 387 files). The suite itself was also fixed: it could
never pass in a clean checkout, because of uncommitted fixtures and a
gitignored dependency. It now skips those suites explicitly with a reason.

## 4. Language semantics that are uniform everywhere

- **Key deletion:** `o.k := _` (or `<- _`) deletes the key on every
  backend, including the self-hosted VMs. Pattern matching with `_` is
  unchanged: the FizzBuzz `[0, _]` / `[_, 0]` / `_ ->` check is identical
  everywhere.
- **Object API in std:**
  - `filter`, `exclude` and `separate` work on objects. The predicate gets
    `(value, key)`. Before, `std.filter` on an object crashed.
  - New `omit(obj, keys...)` and `pick(obj, keys...)`.
- **Tombstones gone:** the libraries no longer leave `?` tombstones in
  long-lived maps. Affected maps include the VFS, shell aliases, font
  caches, the event bus, the accessibility tree, the GUI instance cache,
  thread stores and JVM monitors. Tombstones grew without bound and slowed
  every scan. On the benchmark, 100x `keys()` + `len()` over a churned map
  took ~1500 ms with tombstones and ~0–8 ms after the change (details in
  `docs/key-deletion-speed-plan.md`).

## 5. What code cannot fix, and what is still open

The fair parts of the assessment:

- **Ecosystem and adoption** are small. JS, Python and Lua have decades of
  packages and users. No commit changes that. What a commit *can* change is
  whether the language is correct, fast where it claims to be, and
  consistent across targets. That is what this pass addressed.
- **Interpreter speed:** the bytecode VM trails Lua 5.4 (see above).
- **Go boxed values:** Go output keeps every value in an `interface{}`, so
  allocation dominates (sieve: ~31% in `mallocgc`). Fixing it means typed
  lowering beyond today's int-only fast path.
- **String aliasing differs by backend.** Natively, `s << x` mutates the
  string, so aliases see the change. C and Go strings are values, so only
  the re-bound name sees it. No conformance case depends on it yet.
- **Equality across interpreters:** `zs = ys` on two distinct but equal
  lists returns `true` on the bytecode VM and `false` on the tree-walker.
  Which one is right is an open design question.
- **C builtin coverage:** the C runtime lacks sockets, websockets, `req` /
  `listen`, `memread` / `memwrite`, threads (`lock_thread`) and several
  `___runtime_*` introspection calls. Programs that need them should target
  native or Go.

## Reproduce

```sh
# behaviour suite, tree-walk and bytecode
./magnolia --no-hints test/main.oak
./magnolia --no-hints -b test/main.oak
# the same suite compiled to JS (~14 min build; needs node)
make test-js
# cross-backend conformance (needs node, go, gcc for those columns)
test/conformance/run.sh
go test -count=1 -run TestConformanceCorpus ./test/go
# static audit
./magnolia --no-hints tools/unbound.oak lib/*.oak
# benchmarks (Lua via lupa, optional)
python3 bench/compare/run.py --reps 3
```
