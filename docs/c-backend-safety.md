# C backend: indirect-call correctness and temporary ownership

## Function identity and handler removal

`mg_val_eq` previously returned false for every pair of C closures, even two
aliases of the same closure. Generated C now compares the closure-record
pointers. Aliases remain equal through `=`, `==`, `!=` and nested structural
equality; distinct captured closure records do not become equal just because
they share a code trampoline. This fixes the original
`test/conformance-event-bus-handler-removal.test.oak` regression, including repeated subscriptions for
one handler. `c_function_identity` and `event_bus_handler_identity` exercise
aliases, different literal sites, nested equality, one-shot listeners and event
isolation across native, bytecode, JavaScript, generated Go and C.

This is a **partial** correction, not a universal function-identity guarantee.
The C generator uses static closure records for captureless literal sites, so
separate evaluations at the same factory site compare equal even though native
and JS treat them as distinct. Generated Go shows the same result for the
captureless fixture. Removing one of two such handlers can remove both on
C and Go. The `function_factory_identity` fixture records these known
divergences and checks that generated C keeps separate captured handlers
distinct. Where individual subscription identity matters on affected backends,
remove by token rather than by handler. These fixes do not make event buses
concurrent or address unrelated C memory ownership and NUL-key issues.

The bytecode VM also formerly compared function-template indices: distinct
closures from the same site were equal, and `off` could remove both. It now
compares the existing closure instances instead, matching the native engine for
the captured and captureless factory cases. `test/conformance-closure-instance-identity.test.oak` covers
aliases, separate closures with equal captured values, nested equality, `!=`,
match arms and calls; `function_factory_identity` exercises both handler
removal cases. A Go test also checks returned closures across the `std.map`
VM/tree-walker builtin boundary. This does not establish identity parity for
explicit engine-switching or every possible function representation.

Local verification included the identity/event fixtures on all five backends
(the factory fixture reports two KNOWN divergences), 58 native/bytecode
conformance checks, a broader C run with 30 passes and two KNOWN cases, and 30
seeded optimized/unoptimized C object comparisons. Four earlier identity/event
fixtures also passed unoptimized C and three passed AddressSanitizer with leak
detection disabled. The VM's Go unit and root Go tests passed; its Oak suite
reported 4,122 passes and 6 skips, with mg and applet suites omitted for
missing prerequisites. This does not establish freedom from leaks or full
backend parity. GitHub CI has not yet run. Reproduce the cross-backend portion
with:

```sh
MAGNOLIA test/main.oak conformance-closure-instance-identity conformance-event-bus-handler-removal
test/conformance/run.sh -m MAGNOLIA c_function_identity event_bus_handler_identity function_factory_identity
```

## Integer-specialization correctness

C integer-parameter inference formerly examined visible direct call sites but
also used its conclusions inside boxed functions reached through arbitrary
function values. A function called directly with an integer could later be
called indirectly with a string, float, boolean or list, so the callee would
read the wrong tagged union member. Separate global-integer shadows also made
unproven assumptions about writes through computed keys and nested closures.

The current conservative fix **disables inferred integer parameter flags and
global integer shadows**. Calls and global reads stay boxed when those proofs
would otherwise be needed. Local integer optimizations remain; this change is
not a proof that every C optimization is sound. The computed-key traversal in
the dormant global proof was also corrected, but that alone does not establish
that the whole proof is safe. It remains disabled.

`c_imported_default`, `c_specialization_paths`, `c_specialization_capture`
and `c_specialization_globals` now match their common expected outputs on the
C backend instead of being recorded as known divergences. The new
`c_dynamic_call_safety` covers function values held in objects, callback
forwarding, computed-key/closure global writes and parameter shadowing. Those
five fixtures, plus computed calls, null bindings, match and spread lifetime,
passed native, bytecode, JS, Go and C; the five specialization fixtures plus
spread also passed unoptimized C. This is focused evidence, not full backend
parity or verification of all call, shadow, alias and effect interactions.
A separate C-only run passed 38 more fixtures spanning core semantics,
macros, app and simulation code; the full suite was not run.
Old backend-specific `.c.expected` files are retained as historical data;
`test/conformance/run.sh` uses them **only** when the corresponding entry is in
`test/conformance/KNOWN`.

There is a measurable cost. On one shared Linux x86-64 Xeon host, GCC 12.2
`-O2`, seven alternating checked fresh-process samples from
`python3 bench/bench-c-safety-compare.py BEFORE AFTER --samples 7`:

| Workload | Before median ms (range) | After median ms (range) |
|---|---:|---:|
| 1,000,000-step integer recurrence | 17.64 (16.94–18.19) | 30.31 (29.11–31.12) |
| Small recursive Fibonacci workload | 2.06 (1.99–2.28) | 19.30 (18.97–28.24) |

Compilation was excluded; wall time includes process startup. The before
binary SHA-256 was
`89a49861c5361dc973020a375c9cf3788cd3d20db7073b2a2993cea21d282f50`
and the after binary was
`15b3314c5b90869127355c399020a204c28b46d3fb2bcc4373a52426b10ad522`.
These two workloads show a real local cost of this conservative change; they
are not a general speed ranking. Future work should retain a fully generic
boxed entry for escaped calls and only use typed variants with defensible
argument, return, global-write and callback guards; the existing direct-site
analysis alone is not sufficient.

## Object-literal correctness and temporary storage

C object literal construction had two separate observable divergences. For
all-static keys, the packed constructor kept duplicate entries instead of
letting the last value win. For computed keys, the generic constructor used
ordinary assignment, which deletes a key assigned `_`; in a literal, `_` is
a present value. The static-key emitter now evaluates and snapshots **all**
values in order, then deduplicates its known keys at build time, keeping the
last value. Computed-key construction uses insertion semantics that retain
`_`; later ordinary assignment of `_` still deletes the key. The packed
constructor keeps its existing fast runtime path for unique keys.

Computed-key construction also allocated a temporary key/value array and key
snapshots. The constructor now consumes and frees those temporary buffers after
it has copied keys and values into the new object. It does **not** free stored
values or the resulting object. A non-string key conversion now reuses its
already-owned string rather than copying it a second time. Computed string
keys are still snapshotted before their values are evaluated.

`conformance-c-object-literal-entries` covers duplicate static and computed keys, `_`
versus deletion, evaluation order, a larger object, returned closures, shared
values, and atom, integer, float and string keys. It passes all five backends,
unoptimized C, and an AddressSanitizer run with leak detection disabled.
`python3 test/tooling/test_c_object_literals.py --magnolia BINARY` additionally
compares 30 deterministic literal/deletion cases against the native engine in
both optimized and unoptimized C; the earlier C generator fails this oracle.
A focused set of ten fixtures passed all five backends and nine more C-only
fixtures passed. This does not prove correctness for all object keys or other
object operations.
One specific remaining divergence is recorded as `c_object_nul_key`: C
object keys use NUL-terminated strings, so `a` and `a` followed by a NUL and
more bytes collide. The native, bytecode, JS and Go fixtures distinguish them.
Fixing this needs length-aware key storage, equality and hashing throughout
the object runtime, not just literal construction.

Five alternating checked fresh-process samples on the same class of shared
Linux x86-64 host, GCC `-O2`, using
`python3 bench/bench-c-object-memory.py BEFORE AFTER --samples 5`:

| Literal, iterations | Before peak RSS KiB median (range) | After peak RSS KiB median (range) | Before / after wall median |
|---|---:|---:|---:|
| Computed, 100,000 | 62,804 (62,756–62,828) | 45,616 (45,576–45,792) | 49.26 / 38.11 ms |
| Computed, 300,000 | 184,644 (184,628–184,836) | 133,136 (133,072–133,336) | 144.91 / 116.33 ms |
| Static, 100,000 | 45,768 (45,568–45,800) | 45,692 (45,636–45,796) | 27.06 / 28.32 ms |
| Static, 300,000 | 133,196 (133,076–133,264) | 133,132 (133,084–133,192) | 78.29 / 82.20 ms |

Compilation is excluded and wall time includes startup. The static comparison
has overlapping ranges; it does not establish an improvement. These synthetic
loops allocate new objects and the current C runtime does not reclaim them, so
RSS still grows substantially. Peak RSS is not live heap. Raw samples,
checksums and before/after binary hashes are in
[`c-object-2026-11-26.json`](../bench/language-snapshot/c-object-2026-11-26.json).
The baseline already included the separate spread-array fix.

A separate five-pair spot check of Magnolia's C **emission** time (GCC not
included, process startup included) found medians before/after of
191.55/200.79 ms for the churn fixture and 2,696.48/3,013.70 ms for
`test/conformance/objects.oak`. Respective ranges were 187.50–215.18 /
190.17–229.32 ms and 2,424.59–3,028.21 / 2,705.02–3,343.80 ms. These
overlap and ran on a shared host, with other work present; they warrant a
controlled compiler-build benchmark, not a general compile-time conclusion.
To reproduce the measurement, time alternating invocations of each binary:
`BINARY --no-hints build --c --entry SOURCE --output OUTPUT.c`.

## Temporary spread-call arguments

`mg_spread_from` allocates a **temporary argument array**. A callee borrows
that array for the duration of a call; its Oak values can point to shared
objects, closures or a newly built rest list and must not be freed with the
array. Previously neither dynamic nor named spread-call lowering reclaimed the
array. Generated C now releases it **after** a dynamic/fixed call returns, or
**after** the argument values have been copied into the fixed/rest adapter.
It does not free the elements or the rest list.

`c_spread_lifetime` verifies direct, function-value and method calls, zero and
partial argument lists, rest-list aliasing, mutation and returned closures
capturing arguments or rest lists that outlive the temporary argument array
across native, bytecode, JS, Go and C.
It also passes unoptimized C. The fixture is exercised under AddressSanitizer
with leak detection disabled: that checks tested use-after-free/bounds errors,
not general leak freedom.

A separate five-pair alternating run of
`python3 bench/bench-c-spread-memory.py BEFORE AFTER --samples 5` reused one
input list, made one named and one function-value spread call per iteration,
and checked each result. Both binaries include the integer-safety fix; only
spread-array handling differs. Whole-process peak RSS in KiB and wall medians:

| Iterations | Before RSS median (range) | After RSS median (range) | Before/after wall median |
|---|---:|---:|---:|
| 100,000 | 14,376 (14,304–14,484) | 1,868 (1,812–1,928) | 13.15 / 6.71 ms |
| 500,000 | 64,368 (64,324–64,540) | 1,880 (1,868–2,036) | 69.33 / 36.96 ms |

Machine and compiler are the same kind of shared Linux x86-64 environment as
above; raw samples, checksums and binary hashes are in
[`c-spread-2026-11-26.json`](../bench/language-snapshot/c-spread-2026-11-26.json).
RSS includes the whole process, not live heap. This is one targeted ownership
fix and workload; it is not a general C-runtime memory-management solution.

**Still open:** short-lived Oak lists, objects, strings, captured environments
and rest-list allocations can still grow without general reclamation. The
allocation-churn probe in [language landscape](language-landscape.md) remains
a separate known risk. Do not add unconditional scope-based frees: lists can
escape through aliases, returned values, closures, containers and cycles.
