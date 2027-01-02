# Generated Go: integer object keys and deletion

## Changes

Generated Go stores Oak objects in `map[string]OakValue`. Computed integer
keys must be converted to strings for both lookup and assignment, including
`object.(key) <- _` deletion. The prior `__oak_setv` first converted **every**
key through `__as_oak_string`, then converted integer keys again through
`mgIntStr`. Integer writes and deletes now select the integer conversion first;
other key types retain the existing conversion path. Key and value expressions
still use the existing lowering and evaluation order.

The 8,192-entry integer-key string table was previously filled eagerly in every
generated Go process. It now fills independent 64-key blocks on first use,
with `sync.Once` protecting each block. Keys 0–99 use `strconv.Itoa` directly;
negative keys and keys at least 8,192 remain uncached. The cache is bounded,
but touched blocks remain for the life of the process, and a first use pays
for its block. `sync.Once` protects this cache only: it does **not** make Oak
objects, event buses or scopes safe for concurrent mutation. The exact
allocation behavior of `strconv` is a Go implementation detail, not a language
guarantee.

The change does not alter `_` semantics or add automatic resource cleanup.
Go's garbage collector can reclaim unreachable values, but deleting a key does
not imply immediate collection or that no aliases exist.

## Verification

- `conformance-go-object-key-delete` checks computed-key/value evaluation order, integer
  boundaries, negative keys, string/atom/float keys, deletion, null values and
  surviving aliases. It passed native, bytecode, JS, Go and C, plus unoptimized
  generated Go.
- `test/tooling/test_go_object_keys.py --magnolia BINARY` generates Go and runs the
  Go race detector against cold concurrent cache-block initialization. Each
  goroutine uses its own object; the cache alone is shared. It also checks
  integer boundaries and non-integer set/delete behavior. This tests the cache,
  not concurrent writes to the same Oak map.
- A focused Go-only run passed 33 conformance fixtures spanning objects,
  closures, lifecycle, event buses, Unicode and simulation. Selected Go
  integration tests passed. The entire suite and GitHub CI were not run here.

## Measurements

These are narrow local results, not a general Go-backend speed claim. Five
alternating checked samples on a shared Linux x86-64 Intel Xeon host with
`GOMAXPROCS=1`, Go `1.26.6`, and GCC `12.2` for the small `wait4` helper.
The two Magnolia binaries embed libraries from a dirty worktree; their SHA-256
hashes, individual samples, generated artifact sizes and command settings are
in [`go-object-keys-2026-11-26.json`](../bench/language-snapshot/go-object-keys-2026-11-26.json).
Code generation and compilation are excluded. Process wall time includes
startup. Peak RSS is whole-process `wait4` maximum, not live heap.

**Warm runtime microbenchmarks:** each Go benchmark operation sets and then
deletes one key from an otherwise empty object. The key's cache block is warmed
before the timer. `B/op` and `allocs/op` are Go benchmark allocation metrics,
not process RSS. Median nanoseconds and sample ranges:

| Key | Before ns/op (range), B/op, allocs/op | After ns/op (range), B/op, allocs/op |
|---|---:|---:|
| Cached integer `1024` | 73.85 (58.28–80.10), 8, 2 | 43.98 (36.51–47.64), 0, 0 |
| Uncached integer `9001` | 113.90 (96.22–139.50), 16, 4 | 85.89 (69.34–133.50), 8, 2 |
| Negative integer `-3` | 132.70 (109.20–156.00), 8, 4 | 75.14 (65.01–91.28), 4, 2 |
| Small integer `7` | 44.01 (39.88–49.09), 0, 0 | 43.71 (40.78–51.12), 0, 0 |
| String `item` | 41.48 (30.80–53.77), 0, 0 | 37.97 (31.48–43.23), 0, 0 |

These isolate the runtime helper with a reused key; emitted application code
can incur boxing, lookup, loop, GC and other costs. The first access to an
uninitialized block is deliberately excluded from the warm microbenchmark;
its isolated latency and allocation cost have not been measured here.

**Fresh processes:** a program with no integer object keys had median startup
wall time 3.76 ms (3.36–4.23) before and 3.08 ms (2.78–3.81) after; ranges
overlap. Its median peak RSS was 5,648 / 5,160 KiB. One separate Go
`GODEBUG=inittrace=1` observation reported the generated `main` package
initialization at 36,304 bytes / 8,113 allocations before versus 4,656 bytes /
21 allocations after. This includes other `main` initializers and is a single
diagnostic observation, not a universal startup guarantee.

A checked generated-Go workload performing one million integer-key insert,
read and delete cycles had median wall time 362.02 / 298.35 ms for keys
`1000..1099` and 313.52 / 275.18 ms for keys `9000..9099` before/after.
Both before/after ranges overlap substantially; they are not conclusive
whole-program speedups. Inputs and checksums are in the raw JSON.

A separate five-pair check used real library code, reported in
[`go-library-keys-2026-11-26.json`](../bench/language-snapshot/go-library-keys-2026-11-26.json).
For 10,000 `app-core` own/release operations, median wall time was 26.24 ms
before and 21.51 ms after (ranges 21.84–29.18 / 20.74–26.82 ms). For 10,000
event subscribe/remove operations it was 32.07 / 38.78 ms (ranges
30.73–44.19 / 26.08–43.78 ms). The overlapping ranges do not establish a
reliable direction for these library workloads.

Reproduce with Magnolia binaries built from the respective versions:

```sh
python3 bench/bench-go-object-keys.py BEFORE AFTER --samples 5 --output tmp/go-object-results.json
python3 bench/bench-library-deletion.py BEFORE AFTER --modes go --cases scope event event-miss batch \
  --scope-iterations 1000 10000 --event-iterations 1000 10000 \
  --miss-iterations 10000 50000 --batch-iterations 100 --samples 5
```

The first runner checks every program result, alternates binaries, records
individual process metrics and Go benchmark allocations, and reports one
`inittrace` observation. The second uses the current library fixtures with
each binary's embedded runtime and libraries. Both require Linux, Go and GCC.
