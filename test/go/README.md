# Go tests

Go tests live in two places, according to the boundary they exercise:

- `test/go` contains CLI, generated-backend and other black-box integration
  tests. These build the real root command and, where relevant, run it outside
  the checkout to verify its embedded resources.
- `internal/runtime` contains white-box tests and benchmarks next to the
  runtime/compiler package. These need access to private Go symbols and cannot
  be moved to a different package without changing or losing their coverage.

Run both, or select an individual package:

```sh
go test -short ./...
go test ./internal/runtime
go test ./test/go
go test ./test/go -run '^TestGoCodegenConformance$'
```

Both test packages set their working directory to the repository root because
fixtures and subprocesses use repository-relative paths. The command at the
root still builds with `go build .` and embeds the distribution resources; its
runtime package receives that embedded filesystem before executing the CLI.
White-box tests supply the checkout filesystem instead, while
`TestEmbeddedStdlibMatchesCheckout` verifies the complete embedded standard
library in a real CLI built from the checkout and run from a temporary directory.

For selected value-only integration tests, the `magnolia_testprobe` build tag
adds a test-only entry point to a temporary executable. It calls the production
`Context.Eval` or `Context.EvalBytecode` and returns its value. It is not
included in the shipped CLI. Browser, OS, subprocess and native host integration
checks remain separate from the registered Oak suites because those boundaries
cannot be exercised by pure Oak assertions alone.
