# Go CLI and backend integration tests

These tests exercise the built Magnolia CLI, generated programs, and selected
internal packages without accessing the root Go package's private symbols. Run
them from the repository root:

```sh
go test ./test/go
go test ./test/go -run '^TestGoCodegenConformance$'
go test -short ./...
```

`TestMain` sets this test process's working directory to the repository root;
existing integration fixtures and subprocesses use paths relative to it.

The migration is partial. Tests that access unexported runtime/compiler symbols
remain next to the root `package main` source: Go compiles a directory as one
package, and moving these files alone would lose their access. Moving them all
requires a runtime package refactor and updates to the `go test .` workflows;
merely relocating the files would disable or break coverage. `go test ./...`
continues to include both locations. Targeted tests in this directory must use
`./test/go` instead of `.`. The Wasm CLI, write-path resolver, eager-library
list, and packed-VFS decoder were extracted to `internal/wasmcli`,
`internal/pathresolve`, `internal/stdlib`, and `internal/packvfs` so relocated
tests can use the production implementation without copying it. Snapshot and
pack integration tests pin their trailer magic independently. The relocated
conformance-corpus test now executes the built CLI on both native engines;
the root embedding tests still exercise the in-process print hook separately.
The relocated embedded GUI, AVM1 and SMTP import tests likewise execute a real
CLI from outside the checkout so imports must resolve from embedded libraries.
For selected value-only tests, the `magnolia_testprobe` build tag adds a
test-only entry point to a temporary executable, which calls production `Context.Eval` or
`Context.EvalBytecode` and returns its `Value.String()`, or verifies and returns
raw string contents when a test requires string type. It is not included in
the shipped CLI. Tests depending on shared process state, Go values, native
handles, OS threads or multiple evaluations in one context cannot simply use
this subprocess adapter and remain in the root pending a suitable refactor.
The original builtin-control, bytecode-statement and comprehend-systems files
were split: their value-only cases moved here, while stateful context, VM-stack
and managed-value checks remain in explicit root `*_internal_test.go` files.
Both locations are included in the targeted CI commands.

A first attempt to extract the VM operand decoder was reverted: with Go 1.26.0,
the VM loop lost all 74 U16/I32 call-site inlinings despite the helper itself
being inlineable. Its tests stay at the root until a migration preserves that
hot-path property. This is an inlining observation, not a timing result.
