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
known divergences; `tools/test_function_factory_divergence.py` additionally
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
tools/conformance.sh -m MAGNOLIA c_function_identity closure_instance_identity function_factory_identity event_bus_handler_removal event_bus_handler_identity event_name_snapshot event_name_types event_name_churn
python3 tools/test_function_factory_divergence.py --magnolia MAGNOLIA
```
