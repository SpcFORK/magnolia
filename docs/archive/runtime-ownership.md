# Runtime ownership: engine-owned connection state (C24)

Magnolia's runtime state keeps moving out of package-level Go variables into the
interpreter engine, so that everything live can be inspected and controlled from
inside the language. This document records the connection-registry slice.

## What changed

The raw-socket and WebSocket registries (`wsConnMap`, `wsNextConnID`,
`socketConnMap`, `socketNextID` and their mutexes) were package-level mutable
state. They now live on the `engine` struct (`netLock`, `socketConns`,
`nextSockID`, `wsConns`, `nextWsID`) and are initialized per engine in
`NewContext`. `ChildContext` shares the parent engine, so every context in one
program sees and controls the same connection state.

`storeWebsocket`, `storeSocket`, `removeSocket`, `removeWebsocket` are now
`*Context` methods instead of package functions. Socket handle ids restart at 0
per engine instead of per process; two engines are fully independent, which also
removed the global save/restore dance from tests.

## Magnolia-facing introspection and control

New native builtins (Go engine only; not part of the Oak-VM or `--go` bundle
surfaces):

- `___runtime_sockets()` returns `{sockets: [...], websockets: [...]}` where
  each raw-socket entry is `{id, tls, server}` and each websocket entry is
  `{id}`. Lists are sorted by id for deterministic output.
- `___runtime_close_all()` force-closes every live connection the engine owns,
  removes the handles, and returns `{sockets: n, websockets: m}` counts. Closed
  handles are permanently invalid for every context sharing the engine.

Standard-library wrappers:

- `socket.list()` / `socket.closeAll()` (raw socket count)
- `websocket.list()` / `websocket.closeAll()` (websocket count)

## Evidence

- `TestEngineOwnedConnectionRegistries`: fresh-engine independence, live
  inventory contents (`{id, tls, server}`), websocket id space, child-context
  sharing, close-all counts, invalid handles afterwards, empty inventory.
- `TestGetStoreRemoveWebsocket` updated to the engine-owned API without global
  state juggling.
- End-to-end smoke with the built binary: connect to a live TCP listener →
  inventory shows `[{id: 0, server: false, tls: false}]`; `socket.closeAll()`
  returns 1; inventory is `[] / []` afterwards; exit 0.
- Full `go test ./...` PASS (root 67.121s, internal/wasm 0.335s);
  `go test -race ./internal/wasm` and `go vet ./internal/wasm` PASS.

## Channel and file registries

The remaining engine registries got the same treatment: `chanMap` (Go-interop
channels) and `fileMap` (open file descriptors) are now inventoried and
controllable from Magnolia:

- `___runtime_chans()` → `{channels: [{id, cap, queued}]}` (sorted by id)
- `___runtime_drop_chans()` → removes all channel handles (orphaned channels
  are collected; the underlying Go channels are not force-closed, avoiding
  send-on-closed panics)
- `___runtime_files()` → `{files: [{fd, name}]}`
- `___runtime_close_files()` → force-closes and drops every engine-owned fd

## The `runtime` library facade

`lib/runtime.oak` is the single reusable Magnolia-facing control surface over
all engine-owned state — `sockets()`, `websockets()`, `channels()`, `files()`,
`wasmModules()` and one bounded `closeAll()` covering every registry. The
`socket` and `websocket` libraries expose the same engine state through their
own inventory/lifecycle functions, so programs reach the same state from the
surface that fits the problem. `wasm` state is reported via `___wasm_state()`;
compiled-module handles live in the registry described below.

## Compiled Wasm module registry

The same pattern now covers Wasm: `___wasm_compile` registers decoded+validated
modules in an engine-owned map (`wasmMods`, `nextWasmID`, `wasmLock`) instead of
returning unmanaged values. Handles are `{type: 'wasm', id}` objects; `free` is
permanent engine-wide; child contexts share the registry. Persistent
instances (`___wasm_instantiate`) live in a second engine-owned registry with
`{type: 'wasm-instance', id}` handles, and host-function imports let compiled
modules call back into Magnolia synchronously — the first step toward running
generated modules natively with Magnolia-mediated I/O. This is registered on
the bytecode VM as well (`lib/Virtual.oak`), and the C24 connection builtins
were retroactively registered there too, so both engines expose identical
runtime-control surfaces. Generated `--go` bundles intentionally omit these
builtins, matching how socket/websocket builtins are omitted there.

## Dependency audit context

`tools/runtimeaudit` (read-only, dev tool) inventories non-stdlib dependencies
and package-level variables. Current production dependency graph has exactly two
non-stdlib direct dependencies: `github.com/chzyer/readline` (REPL) and
`github.com/gorilla/websocket` (WebSocket builtins). Replacing either requires
measured correctness/performance evidence; the registry move above is a
prerequisite step that changes no hot-path code (connection setup/teardown only).
