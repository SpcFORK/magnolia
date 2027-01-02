# Build performance investigation

`magnolia build` currently discovers and parses imports sequentially, then uses `thread.pmap` to compile sorted modules in parallel before rendering the combined bundle. Rendering and JavaScript runtime tree-shaking happen after the compilation map. The parser, hint passes, macro expansion, logs, import canonicalization and user-supplied transpilers have observable ordering or shared-state concerns; parallelizing them safely requires more than wrapping the whole build in a pool.

Measure an in-memory web build of an existing entry with:

```sh
magnolia --no-hints bench/bench-build-phases.oak path/to/entry.oak
```

The output separates import resolution from combined compilation/rendering, and reports total wall time and emitted bytes. It intentionally exercises the default hint, macro and transpiler pipeline. This is not a statistical benchmark: compare repeated whole-process runs on the same machine and check the generated output and behavior as well as timing.

## Initial measurements

On a two-logical-CPU Linux environment, one shader/image entry took 57.3 s for import resolution and 39.3 s for compilation plus rendering (96.6 s total). A separate five-iteration `gui-shader.oak` hint-stage microbenchmark showed considerable run-to-run variation. Running null-arm hint analysis concurrently with piece planning did not produce a reliable improvement and was slower in one comparison. The concurrent experiment was not retained.

A trial reused the token-offset table across hint analysis and piece planning. For a small image-only web bundle, three alternating whole-process builds took 1.678/1.805/1.777 s before and 1.799/1.864/1.709 s after; generated files were byte-identical. The medians (1.777 s versus 1.799 s) do not establish an improvement, so that change was also reverted. Larger workloads and other machines may differ; these figures are not a general performance claim.

`worker.oak` provides asynchronous, named tasks with copied messages for independent runtime contexts. It is useful when a workload can be expressed that way, but is not a synchronous shared-AST replacement for `thread.pmap`: functions cannot be sent, the JS event loop cannot synchronously wait on an empty channel, and custom macro/transpiler callbacks and errors must retain their behavior. Future work could isolate immutable per-module preprocessing, bound concurrency, preserve deterministic merge/error ordering, and benchmark memory and complete builds on native and self-hosted targets. Do not enable concurrent callbacks or change macro semantics merely to increase worker usage.
