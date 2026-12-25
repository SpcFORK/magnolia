# Key deletion speed plan

Magnolia deletes object keys by assigning the empty value: `o.k := _`
(every backend: native, bytecode, JS, Go, C, and the self-hosted VMs).
Older libraries predate this and "remove" keys with `o.k <- ?`. That
leaves a **tombstone**: the key stays in the map with a `?` value, and it
still counts in `keys()`, `len()`, `entries()`, `clone()` and every
iteration. Code then filters tombstones back out (`keys(o) |> filter(fn(k)
o.(k) != ?)`), and long-lived maps grow without bound.

This plan lists the replacements that make code **faster**, and only those
(the scope the maintainer asked for). Sites where a tombstone costs nothing
measurable are listed at the end and deliberately left alone.

## Measured cost

`bench/key-deletion.oak`: 100,000 insert/remove cycles on one object,
then 100 rounds of `keys(o)` + `len(o)`:

| removal style | `len(o)` afterwards | 100x `keys()` + `len()` |
| --- | --- | --- |
| tombstone `o.(k) <- ?` | 100000 | ~1500 ms (native and `-b`) |
| delete `o.(k) := _` | 0 | ~0–8 ms |

So a tombstoned map pays O(keys ever inserted) on every scan, where a
deleting map pays O(live keys). The gap grows with uptime, not with load.

## Done in this pass

| Site | Was | Now | Effect |
| --- | --- | --- | --- |
| `lib/collections.oak` LinkedHashMap / LinkedHashSet | rebuilt the order list on every remove (O(n)) | `index.(k) := _` plus a compacting order log | remove/put/get/contains are O(1) amortized |
| `lib/thread.oak` `ConcurrentHashMap.remove` | `map <- map \|> filter(fn(k) k != key)`, O(n), and it **crashed** (`std.filter` does not accept objects) | `map.(key) := _` | O(1), and remove works at all (regression test in `test/thread.test.oak`) |

## Status: all planned replacements implemented

All eight planned sites below are now converted to `:= _` / `<- _`.
Following the request to "refine our implementations by using `_` to
delete; start with std, work your way through it all", the sweep then
covered every library:

- **std.** `std.filter`, `std.exclude` and `std.separate` now accept objects.
  The predicate receives `(value, key)` and the result is a new object.
  Before this, `std.filter` on an object crashed, which is why
  `ConcurrentHashMap.remove` used to crash. New `std.omit(obj, keys...)`
  clones the object and deletes the keys with `:= _`. New
  `std.pick(obj, keys...)` keeps only the listed keys. There are 12 new
  tests (`test/std.test.oak`, 338 total) and a cross-backend case
  (`test/conformance/objects`).
- **Map removal sites (~15).** These now delete instead of tombstoning:
  - the VFS (`deleteFile`, `deleteDir`) and shell aliases (the completion
    `!= ?` filter is gone);
  - the font caches (the Linux `clearFontCache` dead tombstone loop is gone);
  - the event bus, the accessibility node map and the GUI instance cache;
  - the thread-local store and `codegen-c` `fnsDrop`/`ivx2`;
  - the JVM monitor tables. These were listed under "not worth changing";
    they were converted in the full sweep because the change is correct and
    cost-free.
- **Teardown / detach fields (28 sites).** These now delete. Examples are
  window handles, menu bars, tray icons, canvases and SMTP sockets after
  close. The object no longer reports dead fields from `keys()` or `len()`.
- **Kept as `?` on purpose.** These sites are hot-reset slots that are re-set
  right after being cleared, plus list slots, VM registers and Java object
  fields where `?` is a real value (`null`). Deleting there would only add
  re-insert churn.

Backend work that this exposed:

- **C.** Delete is now an O(1) swap-remove. It used to be an O(n) shift plus
  a rehash per delete, and that was the C `map` benchmark timeout: 200k
  inserts and deletes now run in ~230 ms. The C runtime's native `filter`
  (and its fused `|> filter(...)` loop) only walked lists, so it returned
  `[]` for objects. It now filters objects by entry and honours
  atom/string/int shorthand predicates. C also gained `___sort_by`, a stable
  merge sort shared with native, JS and Go.
- **Go.** A fused-HOF guard crashed the build on object subjects; that is
  fixed.

## Planned replacements (speed wins)

Each entry: the location, what it costs today, and the change. In every
case, readers that test `o.(k) = ?` / `!= ?` keep working unchanged, because a
deleted key reads as `?`.

### 1. `lib/gui-render.oak:111`: instance cache eviction (highest value)
- **Today:** the ring-buffer cache evicts with `instanceCache.(oldest) <- ?`.
  The ring bounds the *live* entries at `maxInstanceCache`, but every
  evicted key stays behind as a tombstone. In a long-running GUI the cache
  object grows with every distinct instance key ever rendered. Hashing
  slows down, memory leaks, and any scan of the cache gets slower over
  time.
- **Change:** `instanceCache.(oldest) := _`.
- **Win:** the cache object stays at most `maxInstanceCache` keys forever.

### 2. `lib/shell.oak:1413` + `:1191`: aliases
- **Today:** `removeAlias` writes `aliases.(name) <- ?`. Tab completion then
  runs `keys(aliases) |> filter(fn(k) aliases.(k) != ?)` on every keypress
  and pays for every alias ever removed.
- **Change:** `removeAlias: fn(name) aliases.(name) := _`; completion
  becomes `keys(aliases)` (the filter is dead weight). `getAliases`
  (`clone(aliases)`) also stops returning `?` entries.
- **Win:** completion is O(live aliases) with one pass instead of two.

### 3. `lib/async-event-bus.oak:155`: removing all listeners for an event
- **Today:** `buckets.(key) <- ?`. Every later wildcard dispatch or listing
  that walks `buckets` revisits dead events.
- **Change:** `buckets.(key) := _`.
- **Win:** dispatch/listing cost tracks live events. This matters for buses
  that create per-request or per-entity event names.

### 4. `lib/thread.oak:965`: shared store delete
- **Today:** `store.(key) <- ?` under the mutex. `size`/`keys` over the
  store count dead keys, and the mutex is held longer while doing so.
- **Change:** `store.(key) := _`.
- **Win:** shorter critical sections for scans, and a correct size.

### 5. `lib/Virtual.oak:818`: VFS `deleteFile`
- **Today:** `files.(normalizedPath) <- ?`. `listFiles`/prefix walks
  (`files |> keys() |> each(...)`, lines ~664–801) visit deleted paths and
  must re-check them. Build pipelines that write and delete temp files
  accumulate these.
- **Change:** `files.(normalizedPath) := _`. Note that the self-hosted VM
  must use host deletion here, not `objectFromPairs`. `files` is a host
  object owned by the VFS, not a guest value.
- **Win:** directory listings are O(live files).

### 6. `lib/linux-fonts.oak:225, 236` and `lib/windows-fonts.oak:358`: font caches
- **Today:** eviction writes `_fontCacheMap.(k) <- ?`. The Linux
  `clearFontCache` walks every key just to tombstone it, then replaces the
  map with `{}` anyway.
- **Change:** eviction uses `:= _`. In `clearFontCache`, delete the dead
  `keys(...) |> each(... <- ?)` loop and keep only the reset. Freeing the
  native handles stays in the loop that does `freeFont`.
- **Win:** removes one full O(n) pass per clear, and eviction no longer
  grows the map.

### 7. `lib/gui-accessibility.oak:253`: `accUnregister`
- **Today:** `tree.nodeMap.(id) <- ?`. Accessibility trees churn as widgets
  mount and unmount, and screen-reader queries that enumerate `nodeMap` slow
  down over the window's lifetime.
- **Change:** `tree.nodeMap.(id) := _`.
- **Win:** enumeration tracks mounted widgets only.

### 8. `lib/codegen-c.oak:8167`: `fnsDrop` during specialization
- **Today:** dropped module functions become `st.fns.(k4) <- ?`. Later passes
  iterate `keys(st.fns)` many times (type fixpoint, boxing, emission), and
  each pass visits and re-tests every dropped key.
- **Change:** `st.fns.(k4) := _`. Audit `st.fns.(x) != ?` readers first:
  they are unaffected, since deleted keys read `?`.
- **Win:** fewer keys in the compiler's hottest table, and faster C builds
  for programs that pull in large libraries and then drop most of them.

## Not worth changing (no measurable speed gain)

- `lib/jvm-shared-lanes.oak:158, 387, 433` and `lib/applet-runtime.oak:178`:
  monitor tables. They hold a handful of keys and are cleared with the VM.
  `close()` scans them once. Switching is correct but not faster in
  practice. *(They were converted anyway in the full `_` sweep; see Status.)*
- `lib/avm1-root-timeline.oak:80`: `layers.(op.depth) := ?` assigns `?` with
  `:=`, which is a tombstone too. But timelines have at most a few hundred
  depths and are rebuilt per frame, so it isn't a hot path.

## Guardrails for the replacements

1. Deletion is value-based (`:= _` or `<- _`). Lists are unaffected: list
   slots store `_` as a value, and only object keys are deleted.
2. Pattern matching with `_` is unchanged: `_ ->` arms and `[0, _]` list
   patterns behave exactly as before (verified on every backend with the
   FizzBuzz check).
3. Where a site previously relied on `keys()` including tombstones (for
   example, to remember "seen" keys), keep `<- ?` there. None of the planned
   sites do.
4. Each replacement lands with a focused test, then a run of `test/main.oak`
   on native and `-b`, plus the JS bundle.
