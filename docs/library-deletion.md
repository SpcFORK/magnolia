# Library deletion: correctness and measured trade-offs

## What `_` does

For an **object assignment**, `object.(key) <- _` removes that key. It is not
interchangeable with `object.(key) <- ?`: assigning `?` retains a key whose
value is null, so `keys` and `len` can differ. An object **literal** can contain
an explicit `_` value; it is not an assignment. `_` is also a wildcard in
matching/comparisons, so it is not a reliable sentinel for testing whether an
object contains a key. For lists, assigning `_` to an element does not shrink
the list or make it an object-like delete operation.

Removing a key drops that reference from the object. It does **not** call a
destructor, close a file, force garbage collection, or prove that other aliases
no longer reference the value. Magnolia's generated-C runtime has unreclaimed
allocation paths, including in object handling; these changes are not a general
C garbage collector. Do not delete entries while another API can still observe
them, while a snapshot needs them, or before explicitly releasing an external
resource.

## Changes in the libraries

- **`app-core`:** scopes retain an ordered list for reverse-order disposal and
  bounded tombstone compaction. A private token index is built lazily at the
  first manual release; subsequent registrations update it and release removes
  the token with `_` **before** invoking user cleanup. This replaces repeated
  linear searches over the ordered list. Reentrant release cannot invoke the
  same cleanup twice, and a reentrant registration stays owned. The initial
  index build and compaction still scan the list; the index also consumes
  memory. Scopes remain single-lane and are not thread-safe. Dispose-only
  scopes do not populate the index; disposal also drops the private index
  reference after all callbacks have completed. The prior implementation
  already deleted each entry's cleanup reference before calling it; the new
  deletion removes the token-index entry, not a resource itself.
- **`async/event-bus`:** when the last listener for an event is removed,
  `off` deletes that event's empty private bucket rather than retaining it.
  Listener snapshots remain valid, so listeners removed during an emission
  can still be present in that already-created snapshot. One-shot listeners
  remain reserved before callbacks run. The separate global event-name cache
  was subsequently removed; see the focused comparison below. Other runtime
  allocations and live listeners can still consume memory.

Generated C now compares closure records by identity, so `off(event, handler)`
can remove subscriptions for the same handler or its alias. The
`test/conformance-event-bus-handler-removal.test.oak` and `event_bus_handler_identity` fixtures cover
repeated subscriptions, a different handler, one-shot subscriptions and event
isolation across five backends. This is not full function-equality parity:
separate evaluations of a captureless function literal at the same factory
site may share a C (or generated-Go) function value. The bytecode VM now
compares closure instances instead of function templates, so distinct captured
and captureless factory results remain distinct there. See
[C backend safety](c-backend-safety.md#function-identity-and-handler-removal)
and the `function_factory_identity` known conformance results. When distinct
function instances matter on affected backends, prefer removal by subscription
token. C object keys containing embedded NUL have another separately recorded
divergence.

## Event-name cache removal

The former global cache retained every distinct event-name key, including
names queried without a listener. It also retained mutable strings: mutating a
caller-owned name after registration could make the original event unreachable,
and mutating a callback's atom-conversion string could poison later lookups.
`_eventKey` now converts the current name directly instead of storing it in a
global map. Existing normalization across strings, atoms, integers, booleans
and null is covered by `conformance-event-name-types`. `conformance-event-name-snapshot` covers both
mutation cases, and `event_name_churn` covers repeated names and separate buses.
This removes the unbounded **global conversion cache**, not all runtime memory
growth: active listeners and backend-specific allocations still exist. A key
passed to listeners during one emission may still be shared by those listeners;
this change does not make listener arguments immutable or add concurrency safety.

A separate five-pair fresh-process comparison of the previous bucket-deletion
version and the no-cache version used the same host, GCC flags and measurement
method described below. Compilation was excluded. All processes checked
counts. The comparison ran three 10,000-operation workloads: subscriptions
and removals for distinct names, repeated emissions of one atom, and repeated
emissions of one string. Median wall time in ms (all samples and ranges are in
[`event-name-cache-2026-11-26.json`](../bench/language-snapshot/event-name-cache-2026-11-26.json)):

| Backend | Distinct names before / after | Atom before / after | String before / after |
|---|---:|---:|---:|
| Tree | 403.35 / 436.17 | 368.09 / 380.60 | 370.02 / 368.85 |
| Bytecode | 343.88 / 351.57 | 276.72 / 306.35 | 343.02 / 303.15 |
| JS / Node | 124.50 / 108.55 | 80.45 / 80.06 | 94.74 / 86.16 |
| C | 19.28 / 14.93 | 7.76 / 7.55 | 9.33 / 8.93 |

Most timing ranges overlap; the data do not establish a universal speedup and
some medians are slower. In the distinct-name run, median process peak RSS was
20,984 / 18,204 KiB for tree and 14,088 / 13,136 KiB for C. These are
whole-process peaks, not retained-heap measurements or proof of reclamation.
The before/after binaries and sample values are identified by SHA-256 in the
JSON.

A separate five-pair probe queried **50,000 distinct absent names** without
registering listeners. Every process verified 50,000 checks and zero listeners.
Median wall time and whole-process peak RSS were:

| Backend | Before ms / KiB | After ms / KiB |
|---|---:|---:|
| Tree | 515.90 / 30,736 | 294.73 / 17,800 |
| Bytecode | 348.47 / 31,072 | 221.02 / 19,640 |
| JS / Node | 178.87 / 70,744 | 104.56 / 59,208 |
| C | 42.39 / 12,460 | 21.56 / 8,352 |

These peaks still include other allocations and process startup; they are not
retained-heap measurements or a guarantee of bounded memory. Raw 10,000- and
50,000-name samples and binary hashes are in
[`event-name-misses-2026-11-26.json`](../bench/language-snapshot/event-name-misses-2026-11-26.json).

Reproduce against binaries with the respective embedded libraries:

```sh
python3 bench/bench-library-deletion.py BEFORE AFTER --cases event hot-atom hot-string \
  --event-iterations 1000 10000 --hot-iterations 10000 --samples 5
python3 bench/bench-library-deletion.py BEFORE AFTER --cases event-miss \
  --miss-iterations 10000 50000 --samples 5
```

## Focused measurements

These are workload-specific measurements, **not** a claim that using `_` is
always faster. Five alternating checked fresh-process samples per variant on a
shared Linux x86-64 host (`GOMAXPROCS=1`, Node 22.22.3, GCC 12.2 `-O2`).
Build time is excluded; wall time includes process startup. File-system caches
were warmed, but each Node process starts cold. Ranges and every checksum,
RSS sample, and binary SHA-256 are in
[`library-deletion-lazy-2026-11-26.json`](../bench/language-snapshot/library-deletion-lazy-2026-11-26.json).
The binaries embedded libraries from the dirty worktree, not solely a commit.

**Repeated release:** 1,000 sequential `own`/`release` pairs on one scope;
cleanup count and errors checked on every process.

| Backend | Before median ms (range) | After median ms (range) |
|---|---:|---:|
| Tree | 1,577.48 (1,277.87–1,782.61) | 33.19 (30.73–40.66) |
| Bytecode | 1,605.30 (1,342.55–1,615.30) | 34.98 (33.61–45.62) |
| Generated JS / Node | 111.95 (90.57–125.43) | 51.18 (41.59–51.89) |
| Generated C | 33.83 (24.30–34.95) | 3.52 (2.81–3.57) |

The large difference is primarily avoiding repeated list scans with an index;
it is not a general speedup from the delete operator itself.

**Event churn:** 10,000 distinct event names, each subscribed and removed by
token; the removed and unexpectedly delivered counts are checked.

| Backend | Before median ms (range) | After median ms (range) |
|---|---:|---:|
| Tree | 687.45 (631.15–801.49) | 509.73 (426.28–654.70) |
| Bytecode | 657.28 (455.03–755.44) | 373.13 (335.67–484.27) |
| Generated JS / Node | 168.94 (159.60–247.16) | 147.78 (129.30–228.61) |
| Generated C | 27.71 (22.81–36.05) | 20.79 (16.39–31.60) |

The event wall-time ranges overlap on every backend. In that run generated C
median peak RSS was 20,080 KiB before and 14,040 KiB after, but RSS is a
whole-process peak, not live heap or proof of reclamation. The event-name
cache was present in both versions of that earlier comparison.

**Dispose-only trade-off:** 100 scopes with 128 registrations each, disposed
without a manual release. Median before/after ms: tree 240.84/283.47, bytecode
201.13/217.67, JS 80.14/91.55, C 11.06/10.88. The five-sample ranges overlap
for every backend; these samples do not establish a reliable direction. An
earlier *eager* index had a clear C cost in this probe, so the final index is
created lazily. The eager-index exploratory data are also retained separately
in `bench/language-snapshot/`; do not confuse them with the final lazy results.

To reproduce with binaries built from the respective library versions:

```sh
python3 bench/bench-library-deletion.py BEFORE AFTER --samples 5 --output tmp/library-deletion.json
```

The runner verifies results, alternates before/after order, reports fresh
process wall time and Linux `wait4` peak RSS, and accepts `--modes`, `--cases`
and iteration options for smaller smoke runs. It uses the current fixture
sources with each binary's embedded libraries.

## Regression coverage

`conformance-library-deletion-index` exercises non-sequential deletion of a larger live
index, a missing token before registration, remaining resources and disposal.
`conformance-library-deletion-lifecycle` checks cross-scope token isolation, repeated and
reentrant release, registration during cleanup, listener removal by token,
reentrant emission and re-registration. Existing limit, disposal, app and event
bus suites are also run. These tests are focused; they do not replace a full
library audit or prove concurrency safety.
