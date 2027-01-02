# Kernel and optimization review

This is a status and measurement note, not a claim that Magnolia outperforms
Goose, Go or C in general. The older hyper-optimization plan contains proposals
and historical results; its aspirational language is not evidence of shipped
features or present performance. See [closeout performance](closeout-performance.md)
for the latest recorded cross-language limitations and oracle-checked ledger.

## What actually runs

| Feature | Current use and evidence | Limits / next gate |
| --- | --- | --- |
| `compute` fused expression IR | Explicit `pipeline`, `mapFused`, `filterFused` and `reduceSum` APIs interpret the fused IR on CPU. The `computefuse` benchmark uses this API; it is not automatic fusion of arbitrary Oak code. | Worker-based maps, arbitrary generated sources, actual GPUs and native backends are not broadly qualified. OpenCL elementwise code uses f32, so its results need not match CPU numeric semantics. GPU failure paths may leak host resources. |
| CPU reductions | Reductions now run as ordered CPU folds, with the seed applied once, regardless of requested worker count or `force: 'gpu'`. An exact unfiltered `acc + x` / `x + acc` integer pattern has a fast path and resumes the generic fold on the first non-integer. | Reassociation and parallel reduction require an explicit numeric and identity contract; general reductions cannot be split and added. The old CPU path incorrectly added independently seeded partial results. |
| GPU compute sources | OpenCL, CUDA, GLSL and HLSL elementwise source generation remains available. Reduction source requests now return an error. | The former reduction kernels wrote concurrent work-items into one group output without a reduction or synchronization. There is no GPU reduction execution or performance claim; filter compaction and numerical parity remain open. |
| `jit` runtime specialization | `jit.specialize` parses a restricted function, substitutes constants, uses `codegen-native` and calls the executable-memory bridge; `stride_jit` is a consumer. `call_many` batches bridge crossings. | Prototype, not general Oak compilation: unsupported/unbound forms can produce wrong code, and platform/ABI behavior must be qualified. Calls are not a sandbox for untrusted machine code. Existing benchmarks do not prove a general JIT advantage. |
| JIT mapping lifetime | A Go registry now holds a read lock through `call` and `call_many`; freeing a mapping waits for registered calls and preserves an entry when unmapping reports failure. Two calls can run concurrently. | Freeing any mapping temporarily blocks calls to all mappings. Address reuse can still make an old numeric handle refer to a new mapping; external native calls bypass the registry. This is not cancellation or a complete JIT safety proof. Windows and other native platforms have not been executed in this change. |
| `mir` and HOF fusion | MIR analysis emits advisory fusion and shape information; the Go generator imports MIR. | VM and C/Go general HOF fast paths remain disabled where identity and mutation are unproven. Descriptor generation is not proof that a pipeline executed as a fused native kernel. |
| C integer specialization | The integer call-site analysis now visits computed object keys; `test/object-key-polymorphic.test.oak` tests that particular missed call across backends. Raw variants remain in use for admitted shapes. | Passing a function indirectly can still bypass the inferred argument types. `test/c-specialization-escape.integration.oak` and `test/conformance/c_imported_default.oak` reproduce incorrect generated-C output; do not treat this optimization as generally sound. The imported-default case reinterprets float fallback bits as integers and also causes the headless C mesh failure. A proof of function-value escape/module dispatch or guarded generic fallback is needed. |
| Native parser / VM | Native tree and VM use the same Go parse entry point; VM has targeted static-object-key and operand work. | The Oak and Go frontends remain separate. The VM does not meet the ten-workload M5 target in the recorded closeout. |

## Focused CPU sum measurement

On this Linux/amd64 sandbox with Go 1.26.0, two fresh binaries differing in the
`compute.oak` reduction implementation were run with `GOMAXPROCS=1`. The
10,000-integer, single-worker `bench/compute-reduce.oak` workload checks the
result (`50005000`) on **every** run. Five alternating AB/BA fresh-process
samples per engine include startup and module imports:

| Engine | Before median (range), ms | After median (range), ms |
| --- | ---: | ---: |
| Tree | 305.4 (283.8–344.5) | 121.4 (105.2–132.4) |
| Bytecode | 284.4 (278.2–301.7) | 121.0 (111.9–157.6) |

This is about 2.5x and 2.3x for this one end-to-end workload, respectively,
not a CPU-kernel-only timing or a Goose/Go/C comparison. The baseline uses one
worker, where the old reduction was correct; multi-worker or GPU reduction
performance cannot be fairly compared because the old results were wrong.
The benchmark binaries predate a subsequent guard on direct internal OpenCL
reduction invocation, which does not affect this CPU workload. Their SHA-256
hashes were `e6270c70145bad426f2920c1ad738c86e23ebb4b1f9621821dd8fb44831457b5`
(before) and `06cebfd006f68b7e4d8d8106869c34982867858826718ffd1bd2e65728160581`
(after). They reside in ignored `tmp/` and are not permanent artifacts; the
before state was an uncommitted worktree, so the exact binaries may not be
reconstructible later. Run a new comparison with
`python3 bench/bench-compute-reduce.py --before PATH --after PATH --runs 5`,
after building both binaries and stopping competing workloads. Goose was not
available for this comparison; no new cross-language result is claimed.

## Verification boundaries

`test/compute-reduction.integration.oak` checks subtraction, multiplication,
nonzero seeds, filtering, mixed numeric types, a floating-point ordering case,
empty input, worker counts and forced-GPU fallback, plus source-generation
rejection. `test/go/compute_reduction_test.go` runs it against embedded modules
in tree and bytecode modes. `test/go/jit_registry_test.go` exercises concurrent
registry calls, release ordering and failed-unmap retry, including under Go's
race detector. These are not real GPU, native Windows/macOS or broad JIT
compiler validation.

Magnolia hints were run on the new and modified Oak targets. The review applied
line-break suggestions; declaration moves that placed a binding inside the
conditional that needs it and atom substitutions that would change the public
string-valued input name `x` or `force` option were not applied. An earlier
30-second explicit hints run on `codegen-c.oak` timed out; a later bounded
120-second retry completed and reported findings that still require review.

A conservative experimental escape scan for the known C specialization issue
was rejected: although it passed the small escape fixture, generated-C `fib35`
slowed from a 19.3 ms median to 322.6 ms (three alternating fresh processes,
GCC 12.2 `-O2`, checked result, on the same Linux host). It has been removed;
this measurement is not a general C benchmark, and the soundness issue remains.

Targeted C tail-call fixes avoid writing a missing integer shadow for a boxed
closure parameter and preserve boolean tags for comparison arguments. Raw
integer lowering now falls back to boxed operations when a comparison is an
operand of a binary expression, and boxed `&`/`|` keeps right-side setup
inside the short-circuit branch. `test/conformance-c-boolean-composition.test.oak` checks boolean tags,
nested comparisons, side effects, integer bitwise operations and closure tail
calls across five backends; `c_tail_closure` covers the earlier direct case.
For the checked `fib35` input, before/after generated C was byte-identical and
both GCC `-O2` binaries returned `fib35=9227465`; this is not a compile-time
or general performance measurement. This does not prove all Boolean
expressions or C optimizations sound. In particular, the escaping-function
specialization defect above remains unresolved.

## Compute-backed AI decoding

`ai.topPFilterCompute` is an opt-in real decoding path using `compute.softmax`;
its ranking and masking code is shared with the original `ai.topPFilter`.
The default remains unchanged. The compute softmax previously added the maxima
of separate chunks, rather than taking their maximum: with two workers,
`[1000, 1001]` produced `[0, 0]` and `[-1000, -1001]` produced NaNs. It now
finds the maximum in input order and uses the existing ordered sum. Only the
independent elementwise passes are chunked. This is a correctness fix, not a
claim that all compute helpers are parallel-safe or GPU-qualified.

`compute_ai` checks the single-worker path on native, bytecode, JS and Go;
`compute_ai_workers` checks 1, 2, 4 and 16 workers on native, bytecode and
Go, including extreme offsets, ties, empty lists, non-mutation, exact
probabilities for ordered finite inputs and cutoff-boundary masks against
`ai-nn.softmax` / `ai.topPFilter`. There are 524 grouped checks plus per-value
comparisons in the multiworker fixture. Generated JS multiworker execution
currently fails in the compute channel path; use one worker there. Non-finite
inputs, actual GPU execution and C are not qualified by these tests.

On this Linux/amd64 sandbox, Go 1.26.0, `GOMAXPROCS=4`, five rotated
fresh-process runs per path execute twelve 128-logit nucleus filters and check
a weighted-index checksum (9948) on every run. Times include startup, imports,
filtering, and the checksum:

| Engine | Existing AI median (range), ms | Compute 1 worker | Compute 4 workers |
| --- | ---: | ---: | ---: |
| Tree | 221.3 (197.7–229.3) | 236.6 (230.1–263.2) | 265.6 (259.0–314.3) |
| Bytecode | 198.1 (190.6–239.6) | 237.5 (220.2–243.7) | 253.5 (247.3–258.8) |

For this small workload compute was slower, and the samples are noisy. The
result does not establish relative performance for other input sizes or hosts;
it does not measure a GPU, model inference, or end-to-end token generation.
Repeat with `python3 bench/bench-ai-top-p.py --binary PATH --runs 5` after
building the current binary and stopping competing workloads. The benchmark
compares three entry files under the same binary, not before/after releases.

## Hint-driven kernel-name sanitization

The `compute` hint review identified a string-accumulating fold in `_cSafe`
and a direct `___runtime_sys_info` call. String names now use four standard
`str.replace` passes; list inputs use a single fragment collection and join,
so both retain the original punctuation substitutions. Worker detection now
uses the `runtime.sysInfo` facade. `compute_kernel_names` compares all 512
three-character combinations of ASCII punctuation, `µ` and `😀` with the
original character-by-character implementation, exercises a list input, checks
generated OpenCL source, and checks default worker detection. Baseline and new
implementations passed native, bytecode, JS and Go; this does not execute a
GPU kernel or qualify C. The retained `join-fold` hint in that fixture is the
independent *old implementation used as the differential oracle*, not the
production implementation.

On Linux/amd64, Go 1.26.0, `GOMAXPROCS=1`, five alternating fresh processes per
case and execution mode ran 100 sanitizations per process. Each run checked
the output-length checksum; times include startup, imports and enabled hints:

| Input | Engine | Before median (range), ms | After median (range), ms |
| --- | --- | ---: | ---: |
| 16 characters | Tree | 148.6 (143.7–161.5) | 143.4 (138.7–155.6) |
| 16 characters | Bytecode | 146.0 (135.8–155.9) | 134.7 (124.2–153.8) |
| 600 characters | Tree | 373.0 (368.7–374.3) | 144.8 (136.5–149.4) |
| 600 characters | Bytecode | 374.0 (362.9–392.1) | 139.1 (137.6–155.5) |

The short-name ranges overlap; the long-name result is synthetic and does not
establish end-to-end kernel compilation or GPU speed. The two local binaries
use the same Go code but differ in the embedded compute library (including the
worker-facade change, which this workload does not invoke). Repeat with
`python3 bench/bench-compute-csafe.py --before PATH --after PATH --runs 5` after
building both versions and stopping competing work. A first, generic
range/map/join rewrite was rejected after it measured slower; no speedup is
claimed for that approach.

This is not a clean hints audit: `compute.oak` still has depth findings in
its expression interpreter. The `atom-cmp` suggestions for `'x'`, `'cpu'`
and `'gpu'` would change the string-valued compute API, and the local `sub`
functions flagged by `dup-fn` implement different loops rather than identical
bodies. Those suggestions have not been applied. The hints test suite also
still reports nested-test depth findings; several earlier ones were addressed
by extracting test helpers and intermediate results.
