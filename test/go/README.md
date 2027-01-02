# Go tests

Go test sources live under `test/go`. Black-box CLI and backend integration
tests are in this directory. White-box tests are in `runtime/_whitebox` and
`packages/_whitebox`, grouped by the production package they exercise.
The source under `test/go/testdata` is a generated-code fixture, not a
discovered test package.

Go compiles private-symbol tests as part of the package they test. The Go
command normally requires their files to be next to the implementation. To
keep those sources separate without exporting private APIs, the white-box
harness uses Go's `-overlay` feature: it presents the test files to the actual
production package at test time. The `_whitebox` directories are ignored by
Go's recursive package discovery so they are not accidentally compiled as
independent, unrelated packages. The implementation is not copied or mocked.

Run all packages, including the white-box suites:

```sh
go test -short ./...
```

The `test/go/runtime` and `test/go/packages` packages run the white-box suites
as `TestRuntimeWhiteBox` and `TestWhiteBoxPackages`. They forward short mode,
verbosity, race detection and timeouts. Nested output and failures appear
under those tests. Because Go filters the outer package before running the
harness, use a direct runner for an individual test, a benchmark, a coverage
profile, or a compiled test binary:

```sh
go run ./test/go/runtime/cmd -run '^TestVMFetchOperands$' -v
go run ./test/go/runtime/cmd -race -short
go run ./test/go/runtime/cmd -bench '^BenchmarkBytecode' -run '^$'
go run ./test/go/runtime/cmd -coverprofile runtime-coverage.out
go run ./test/go/runtime/cmd -c -o runtime.test
go run ./test/go/packages/cmd internal/wasm -run '^Test' -v
go run ./test/go/packages/cmd installer/bootstrap -short
```

The direct runners accept standard `go test` flags and report the original
package and test names, failures, and JSON output. The wrappers are included by
`go test ./...`; filtering that command with `-run` for an individual white-box
test will not select the outer wrapper automatically. Likewise, the outer
package's coverage profile does not include the nested processes; use a direct
runner's `-coverprofile` to measure its production package.

The CLI integration and runtime tests set their working directory to the
repository root because fixtures and subprocesses use repository-relative
paths. Other white-box suites run in their original production package's
working directory. The root command still builds with `go build .` and embeds
the distribution resources. Runtime white-box tests supply the checkout
filesystem, while `TestEmbeddedStdlibMatchesCheckout` verifies the complete
embedded standard library in a real CLI built from the checkout and run from
a temporary directory.

For selected value-only integration tests, the `magnolia_testprobe` build tag
adds a test-only entry point to a temporary executable. It calls the production
`Context.Eval` or `Context.EvalBytecode` and returns its value. It is not
included in the shipped CLI. Browser, OS, subprocess and native host integration
checks remain separate from the registered Oak suites because those boundaries
cannot be exercised by pure Oak assertions alone.
