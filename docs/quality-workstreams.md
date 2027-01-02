# Quality workstreams: initial evidence and next gates

This records starting points, not completion of release qualification or a
claim of backend parity.

## Release and CI

Historical hosted Actions for commit `2cbf8f4fbf6b1028ffa594ad1c84c64b147b6a88`
reported Windows conformance failures where expected lines contained CRLF while
the captured Oak output used LF. The repository now forces LF checkout for
byte-exact corpus oracles, with a test simulating `core.autocrlf=true`.
Conformance and benchmark harness tests are included in the Linux integration
job, alongside signed-zero and integer-zero five-backend smoke fixtures (the
JS signed-zero display difference has an exact backend-specific oracle).
Known differences no longer excuse arbitrary other mismatches; output is
compared byte-for-byte including trailing newlines. A local full-corpus run
on Linux yielded 84 passes and one exact known difference across five backends.
Package-level failure annotations also report unfinished tests, including
on a timeout, and the Windows presenter job now emits test failure annotations.
A fresh hosted Windows run is still needed; this does not explain every
historical failure. In the same historical run, Windows installer tests timed
out while `TestInstallerBackgroundBitmapBytes` was active, and a GUI renderer
job failed; neither has been established fixed by the newline change. The
historical Linux integration job reported generated-JS macro tests failing;
its annotations truncate the underlying diagnostic. Later local targeted
macro integration succeeded, but the whole hosted matrix must be rerun.

## Correctness and safety

The Go conformance tests cover signed integer remainder, operand side effects
and selected reentrant list pushes with explicit expected outputs across
interpreter, bytecode and generated Go. Signed-zero folding, float-pool
interning and generated Go/C literal emission now preserve sign in selected
cases; the corpus still records a JS display difference. Details and limits
are in [optimization closeout](optimization-closeout.md#known-limits-and-newly-exposed-debt).
This does not close mutable string aliasing, host API or general backend gaps.
Benchmark command invocation uses
argument vectors; native raw-memory builtins reject wrapping or unrepresentable
ranges. See [security triage](codeql-prerelease-triage.md). The raw APIs remain
unsafe; FFI, compile-time macros and remaining scanner reports require review.
No sandbox is implied.

## Platform, performance, and developer experience

The [support matrix](support-matrix.md) distinguishes real-platform evidence
from cross-builds and headless tests. A local Linux source install ran the
standard-macro sample successfully, and portable GUI renderer/fallback tests
passed; a Windows test binary and bootstrapper were cross-built only. Windows
installer timeout and GUI presenter failures still require diagnosis on the
target or hosted runner. Existing
performance results and limitations are in [competitive matrix](competitive-matrix-c27.md):
operand-fetch microbenchmarks improved on one host, but whole-process ranges
overlapped, so no general speedup is claimed. The generated-Go list-push
correctness fix was also checked with 11 alternating full-process samples of a
300,000-insert fixture: before median 60.789 ms (57.774–72.240), after 59.500 ms
(53.324–64.770). Both matched the oracle; overlapping ranges do not establish a
speedup or absence of costs on other workloads. Reproduce with
`bench/bench-go-list-push-compare.py` using independently built before/after
CLIs. This Linux/amd64 run used Go 1.26.0, `GOMAXPROCS=1` and two warmups;
the temporary before/after CLI SHA-256 hashes were
`ca6e416bc3e019f4808c7f28d98a5a9a4cdcec4782fce6cf6fa097e6044f006b` and
`89ec1d969af9a00dbfa7ea3ae2834a2183619630fa51ad26f43f184ca9b98eb1`.
The historical matrix harness now verifies every repetition against a
fixed oracle, reports mismatches as failure and protects its ledger on filtered
runs; its cached binaries and minimum-only statistic remain limitations. Historical
VS Code and Vim syntax tools were restored and updated for current lexical
syntax; see [editor setup and test boundaries](../tools/oak-vscode/README.md).

Local follow-up validation passed `go test -short ./...`, the targeted
cross-engine Go/record-storage suites, the raw-range guard tests on Linux
amd64 and 386, and a focused race run for the guards. The `go` and `writes`
Oak suites passed 20 tests per native engine, including real buffer read/write.
The benchmark verifier has 14 passing Python tests; a filtered fib smoke run
matched its oracle, with Goose unavailable. These results do not replace the
non-short suite or real Windows/macOS checks.

Release readiness requires a fresh full CI matrix, diagnosed failures, target
platform/device checks, reviewed security findings and repeatable performance
measurements with correct outputs. The local work above is a starting point.
