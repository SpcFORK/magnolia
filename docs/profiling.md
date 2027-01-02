# Profiling Magnolia programs

Detailed profiling instruments the tree-walking interpreter's AST dispatch.
For example:

```sh
magnolia profile bench/bench-shader-noise.oak --detail --scope=noise2D --limit=20
magnolia profile bench/bench-gui-shader.oak --detail --file=gui-shader --json=shader-profile.json
magnolia profile my-program.oak --detail --vm -- one two
```

`--detail` executes the entry file with normal macro preprocessing and without
preloading every library. Imports, forked contexts, worker engines and tracked
asynchronous callbacks contribute rows until the program and its tracked work
finish. The profiler waits just like the normal entry runner; a worker or server
that never finishes will prevent the final report. A runtime error still yields
partial rows and a JSON report if requested. `args()` receives the executable,
entry path and arguments after `--`, rather than the profiler's flags.

The table is sorted by inclusive wall time and reports file, line, column,
lexical function/class scope, statement or expression kind, label, invocation
count, total, average and maximum. A declaration row includes evaluation of its
initializer. Parent IDs describe *lexical AST containment*, not dynamic calls;
filtered, unexecuted or optimized-out parents may be absent. IDs identify sites
within a single report, not between runs. Multiple parses of the same file,
such as worker entries, can produce separate sites with the same location.
Embedded library locations appear as `(lib:name)`.

`--file=TEXT` and `--scope=TEXT` are case-sensitive substring filters applied
to output, not to instrumentation. `--limit=N` restricts printed rows (default
50, zero means all), whereas `--json=FILE` writes all matching rows with
nanosecond totals, phase times, limitations and errors. JSON overwrites the
specified file, except the entry source. Program output remains on stdout.
`--pprof` also writes Go CPU and heap profiles next to the entry file.

## Interpretation and boundaries

- Measurements are elapsed wall time, **not CPU time or self time**. Rows
  include nested work and profiler overhead, may overlap, and must not be
  summed. Multiple threads can accumulate more time than elapsed wall time.
  Locking, timing calls and allocation can materially change program behavior
  and distort small sites; confirm changes with uninstrumented benchmarks.
- A tail call may yield a thunk before the callee executes; its time appears
  separately rather than necessarily under the call site. Parent IDs are not a
  call graph. Builtin/native calls are only measured at their Oak call site.
- Only AST nodes actually dispatched by the interpreter appear. Fast paths,
  optimization and constant folding can skip source nodes, even declarations or
  subexpressions; these do not show as zero rows. Locations are token positions,
  not statement spans or per-line CPU samples. Macro-expanded code has positions
  in expanded text, which may differ from original source. The entry's macro
  expansion occurs before instrumentation, while imports may expand during it.
- Timing includes evaluation and tracked async work after indexation, not entry
  file reading, builtins setup, entry macro expansion or parsing. Entry phases
  and async wait are shown separately. Import parsing/optimization and indexing
  occur while the import is executing. Untracked external work, forced process
  exit, or host crashes can prevent a final report.
- `--vm` performs a **second, uninstrumented** run, including parsing, compile
  and waiting, and can repeat file/network/other side effects. It is not a
  per-expression VM profile and is not directly comparable to instrumented
  evaluation alone. Do not use it on programs unsafe to run twice.

Without `--detail`, `profile` retains its legacy top-level statement profiler,
which preloads all libraries and does not perform normal macro preprocessing.
Use detailed mode when those differences matter.
