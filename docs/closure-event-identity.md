# Closure identity and event-bus retention

The bytecode VM now compares closure instances rather than their function
indices. Separate closures from one template can capture different values;
aliases remain equal. A Go unit test also exercises closures passed through a
`std.map` builtin boundary. Generated C now compares closure-record pointers,
fixing alias equality and removal of ordinary captured event handlers.

This is not full cross-backend identity parity: generated C uses a static
closure record for some captureless literal sites, and generated Go can reuse
captureless function values. Two factory results may thus compare equal and
removing one handler can remove both. Prefer subscription tokens where distinct
handler instances are important. `function_factory_identity` records these two
known divergences; `test/tooling/test_function_factory_divergence.py` additionally
checks their exact current output so a compilation failure is not mistaken for
the known result. Explicit VM/tree engine-switching identity parity has not
been established.

The event bus no longer caches converted names globally. The old cache retained
arbitrarily many distinct names and could be poisoned by mutable caller or
callback strings. Removing the last listener also deletes the private empty
event bucket. Emission still uses a listener snapshot, and a key passed to
listeners during one emission may be shared between them. This change does not
make the event bus thread-safe, guarantee reclamation of every backend object,
or fix the separate generated-C ownership and embedded-NUL key limitations.

With the remote-based candidate built as `MAGNOLIA`, the identity and event
fixtures produced 38 passes and two known results across native, bytecode,
JavaScript, generated Go and C. The two Go closure identity tests and the
existing `TestEventBusIntegration` passed. This is focused testing, not a proof
of general function identity or whole-language backend equivalence.

```sh
go test -count=1 -run '^TestBytecode(ClosureEqualityUsesInstanceIdentity|BridgedClosureIdentity)$' .
MAGNOLIA test/main.oak conformance-closure-instance-identity conformance-event-bus-handler-removal conformance-event-name-snapshot conformance-event-name-types
test/conformance/run.sh -m MAGNOLIA c_function_identity function_factory_identity event_bus_handler_identity event_name_churn
python3 test/tooling/test_function_factory_divergence.py --magnolia MAGNOLIA
```

## Focused event-name measurement

Five alternating fresh-process pairs queried 50,000 distinct absent event
names; each run checked that all lookups missed. The before binary was built
from `4d2e183`; the after binary used the remote-based identity/event change.
The workload makes no subscriptions or removals, so it exercises cache
removal rather than empty-bucket deletion. Compilation is excluded; wall time
includes process startup. Median wall time and process peak RSS (not retained
heap) were:

| Backend | Before ms / KiB | After ms / KiB |
|---|---:|---:|
| Tree | 429.17 / 31,612 | 326.37 / 18,128 |
| Bytecode | 317.89 / 31,452 | 171.28 / 20,332 |
| JS / Node | 153.93 / 71,520 | 90.69 / 59,208 |

These are synthetic results on one shared host, not a general speed claim;
timing ranges overlap in tree mode. Raw samples, binary hashes and 10,000-name
results are in [the JSON](../bench/language-snapshot/event-cache-isolated-2026-11-26.json).
The C baseline could not compile this fixture because it generated duplicate
parameter names for two unused callback parameters. The change replaces those
placeholders with distinct names; no before/after C timing is reported.

```sh
python3 bench/bench-library-deletion.py BEFORE AFTER --samples 5 --modes tree bytecode js --cases event-miss --miss-iterations 10000 50000 --output event-cache.json
```
