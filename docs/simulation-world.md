# Bounded headless simulation world

`simulation-world` is a deliberately small single-lane entity/position store,
not an ECS, scene graph, physics engine, renderer or persistence format. It is
independent of `GUI`, host timing and `app-core`. Each world holds at most 256
entities. Operations are synchronous and have no user callbacks. Do not use the
same world concurrently without external serialization.

```oak
worldLib := import('simulation-world')
w := worldLib.create()
actor := w.spawn(1, 2, 3)
if actor.type = :ok -> {
    id := actor.value
    w.set(id, 4, 5, 6)
    position := w.get(id) // :ok, value: {x: 4, y: 5, z: 6}
    w.remove(id)         // id is now stale
}
w.dispose()
```

- `spawn(x, y, z)` returns `{type: :ok, value: handle}`; positions are bounded
  runtime integers in -1,000,000..1,000,000. Invalid values and full capacity
  return `:error` without creating an entity.
- `get(handle)` returns a fresh position object; `set(handle, x, y, z)` changes
  all coordinates only after validation. Unknown, stale, wrong-world or invalid
  handles return `:error` and do not mutate the world.
- `handles()` returns a fresh list in creation order, excluding removed
  entities. Removing an entity does not change the relative order of survivors;
  new entities append. Mutating a returned list or position cannot mutate world
  storage.
- `remove(handle)` releases one live entity; repeated removal is an error.
  `size()` is the live count, and `state()` is `:active` or `:disposed`.
  `dispose()` is idempotent, empties the world and invalidates its handles;
  all other entity operations return errors after disposal.

Handles are monotonic integer tokens shared by worlds in one loaded module
instance, are never reused within that instance, and fail on exhaustion rather
than wrapping. They are identifiers, **not unforgeable capabilities** or
persistent/network IDs. They do not identify an entity across module reloads,
processes or backends. Caller-controlled code is trusted, and module internals
are not a security boundary. Importing or modifying module state outside this
contract invalidates these guarantees. No save/load, generations across
sessions, hierarchy, components, callback lifecycle, external-resource cleanup
or stable wire format is implied.

A valid coordinate is checked using Magnolia's runtime `:int` type. The JS
backend cannot distinguish an integral-valued floating literal such as `1.0`
from the integer `1`, while tree/bytecode distinguish them. For portable calls,
pass integer values rather than relying on the rejection of integral floats;
non-integral numbers are rejected in the tested backends. See also
`simulation-clock.md` for this existing numeric-representation limitation.

Lookup, removal and enumeration scan at most 256 records; removal rebuilds the
array to avoid unbounded tombstones. No throughput or memory comparison has
been performed. `test/conformance/simulation_world.oak` checks capacity,
identity, snapshots, error paths and disposal. `simulation_world_loop` combines
fixed-step accounting with explicit ordered inputs; `simulation_world_draw`
uses `app-core` cleanup and records a `gui-2d` rectangle command. The last is a
headless command test, not proof of actual display or GPU rendering. All three
are tested across the five selected backends; the embedded-module Go fixture
also executes them in tree and bytecode modes.
