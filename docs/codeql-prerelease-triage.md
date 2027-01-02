# Initial daily-14 CodeQL triage

The PR #8 release-commit aggregate check reported 60 untriaged annotations:
22 uncontrolled command-line, 36 uncontrolled-path, and 2 polynomial-regex
findings. The check marked 22 critical and 38 high; those are scanner
classifications, not independently verified exploitability. The release tag
is unchanged and its findings remain open until independently reviewed and
rescanned.

## Started: two polynomial-regex reports

- `bench/cost/run.py`: the prior `--benchtime` validation regex could
  backtrack on a long rejected command-line argument. This is a local developer
  tool, not an authenticated service, but the input is not intrinsically
  bounded. A linear, ASCII-only parser now preserves its accepted grammar.
  Tests cover valid/invalid forms and 200,000-character adversarial inputs.
- `internal/flash-player-java/test_avm2_int.py`: the prior marker search could
  rescan long lines with many `avm2` prefixes. The process output had a 100,000
  byte cap, but the pattern was still unnecessary. Literal searches now
  preserve case-insensitive and same-line behavior. Tests cover positive,
  negative and long repeated-marker inputs.

In addition to committed tests, an exhaustive set of short duration inputs
and 12,000 seeded byte-output cases were compared against the former patterns.
These fixes are on the follow-up branch, not in the published prerelease. A
fresh CodeQL run and independent review are still required before marking the
two reports resolved.

## Started: benchmark fixture metadata

The AOT benchmark runner reads a manifest produced by its own Go test exporter,
then uses fields in output paths and generated Go code. It is a developer tool:
anyone able to modify the exporter already controls repository code executed by
this runner. Still, the manifest is a separate file boundary and need not be
trusted blindly. The follow-up validates ASCII fixture identifiers, integer
values and counts, duplicate names, and resolved source paths within the export
directory before producing a driver or invoking the compiler. This is
defense-in-depth, not a sandbox against a malicious local operator or concurrent
filesystem mutation. Hostile-fixture tests and a real AOT benchmark smoke run
cover the change; rescan and review remain necessary.

## Benchmark shell boundary follow-up

`bench/todo04/run_m5.py` and `bench/todo04/run_bench.py` used shell command
strings containing operator-configurable executable or output paths. In this
local developer-tool context the operator already chooses executable tools;
no remote exploit is established. Nevertheless, a path containing shell syntax
should not silently become an additional command. Both build paths now pass
argument vectors directly to subprocess, and missing M5 executables are
reported as backend failures. Tests exercise paths with spaces and shell
metacharacters and verify they remain single arguments. This does not make an
untrusted executable, source file, environment or output directory safe; the
operator still grants the configured tools their normal privileges. The change
has not been independently reviewed or rescanned and is not a disposition of
any particular CodeQL annotation.

## Raw-memory range arithmetic follow-up

The native `memread` and `memwrite` builtins now reject integer addresses that
cannot fit the platform pointer width and nonempty ranges whose length cannot
fit `int` or whose end would wrap the address space. Tests cover wrapping
addresses on amd64 and truncation/oversize lengths on 386, without dereferencing
those invalid addresses. Existing zero-length behavior and atom-reference
writes are retained. These checks do **not** establish that a non-wrapping
address is mapped, belongs to the caller, remains live or is writable: raw
memory operations remain unsafe and must not receive untrusted input. This is
not a generated-backend parity claim or a CodeQL finding disposition.

## Still open

The command and path findings include developer-facing benchmark scripts,
test harnesses and Java transformation tools. Some intentionally accept an
executable or path supplied by their operator; that context alone is not a
blanket dismissal. For each annotation, identify who controls the input,
whether it crosses a privilege/trust boundary, and whether file paths, argument
lists, outputs and symlinks are constrained as the tool promises. Add concrete
negative tests for any fix, document intended power and limitations, and use
GitHub's review/disposition process only with evidence. No exploitability
conclusion has been made for the remaining reports.
