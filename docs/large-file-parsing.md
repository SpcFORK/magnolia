# Large-file frontend measurements

Magnolia has two distinct frontends: the Go runtime's native tokenizer/parser,
and the self-hosted Oak `syntax` tokenizer/parser used by tools such as the
build pipeline and hints. The automatic-hints size cutoff is neither a parser
optimization nor a limit on explicit analysis.

## Native frontend

`BenchmarkLargeSourceFrontend` separately times native tokenization and parsing
of checked-in large files. File I/O is outside both measurements, and parse-only
measurements reuse an immutable token stream while allocating new ASTs. Run:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkLargeSourceFrontend' -benchmem .
```

A CPU profile of native parsing of `lib/codegen-c.oak` showed substantial
allocation/GC work and string-literal decoding. The parser now copies valid
unescaped literals directly to owned byte storage. Escaped or invalid UTF-8
literals retain the original decoder; empty literals retain their original nil
payload. A deterministic differential test checks 4,105 literal inputs,
including invalid bytes and escapes, and verifies independent mutable storage.

Local Linux/amd64, Go 1.26, `GOMAXPROCS=1`: five alternating before/after
parse-only runs, 250 ms minimum per sample, gave these medians. The B/op column
is allocated bytes per parse, not peak or retained memory.

| Source | Median ms before / after | B/op before / after |
| --- | ---: | ---: |
| `lib/codegen-c.oak` | 8.08 / 7.91 | 4,120,457 / 4,034,994 |
| `lib/codegen-go.oak` | 5.22 / 4.72 | 2,677,337 / 2,463,025 |
| `lib/GUI.oak` | 2.67 / 2.71 | 1,445,520 / 1,439,944 |
| `lib/hints.oak` | 2.92 / 3.01 | 1,516,122 / 1,495,744 |

Time ranges overlapped for every file, so these samples do not establish a
consistent speedup. Allocation reductions were repeatable in these runs. This
is a targeted native change, not a claim about end-to-end startup or hints.

## Self-hosted frontend

For isolated stages, build Magnolia and run the benchmark script with either
interpreter mode (replace `magnolia` with the built executable):

```sh
magnolia --no-hints -n tools/bench-large-parse.oak lib/codegen-c.oak
magnolia --no-hints -b tools/bench-large-parse.oak lib/codegen-c.oak
```

The script reads source before timing, then times `syntax.tokenize` and
`syntax.parseTokens` separately. In a single local tree-interpreter sample,
`codegen-c.oak` took 3.60 s to tokenize and 6.77 s to parse; `GUI.oak` took
2.18 s and 1.54 s; `hints.oak` took 1.32 s and 2.29 s. These are exploratory
samples, not stable benchmarks or hint-analysis timings. A CPU profile of the
self-hosted C source run was dominated by evaluator execution and allocation/GC;
it did not isolate an Oak-level change safe enough to justify here. The native
literal change does not optimize these self-hosted parser stages. Further work
needs repeatable profiling, cross-backend semantic checks and end-to-end hints
measurements before changing them or removing the automatic-hints cutoff.
