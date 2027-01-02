# Runtime hints and source review

When a source `.oak` file is run normally, the CLI makes a best-effort hints
pass before evaluation. This applies to both tree and bytecode execution. Hints
are diagnostics on stderr, not program output, and do not change the source.
They can be disabled explicitly with `--no-hints`. Binary bundles and CLI
subcommands use different paths and do not run this source-file prepass.

For example, `magnolia file.oak >output.txt` keeps program stdout in the file
while diagnostics remain on stderr. Test harnesses comparing stdout should
capture stdout and stderr separately rather than disable hints merely to avoid
mixing the streams. A harness that intentionally compares combined streams may
still need `--no-hints`. Automatic scans skip files larger than 64 KiB and
print a notice on stderr; run `magnolia hints file.oak` for an explicit full
scan. Hint processing can still add startup time. The pass is best effort: an
engine error does not stop the program and an empty diagnostic stream is not a
guarantee of a clean audit.

Use `magnolia hints file.oak` for a fuller source review and `magnolia hints
--all` to examine the top-level `lib/*.oak` and `cmd/*.oak` files in dependency
order. `--all` is not recursive and does not include tests, samples, or tools;
pass those explicitly. For a per-file bounded audit of those trees with
incremental results, use:

```sh
python3 tools/audit-hints.py --cli ./magnolia --output tmp/hints-audit.jsonl
# Retry only failed, timed-out or truncated entries; use the same roots.
python3 tools/audit-hints.py --cli ./magnolia --retry-report tmp/hints-audit.jsonl \
  --output tmp/hints-retry.jsonl --timeout 120
```

The default roots are `lib`, `cmd`, `test`, `tools`, and `samples`; use
`--roots` to include other Oak trees such as `bench`, `www`, and `installer`.
The retry report must be a different file from the original and its paths must
belong to the selected roots.

The JSON Lines report is flushed after each completed or timed-out file. Runs
start a fresh report; a timeout, error or truncated output requires follow-up
and is not a clean result. An `ok` status means the command completed, not that
there are no findings. Source changes during or after a run can make results
stale. Worker processes use separate temporary directories because the hints
command writes a ledger. A report is guidance, not proof: a suggested rewrite
may change evaluation order, closure capture, callback arity, or a test's
intent. Review and run behavior tests before adopting it. Do not bulk-apply
`--fix` merely because the resulting source parses.

### Moving a declaration into an `if`

`decl-into-if` is report-only: `hints --fix` does not apply it. Its current
suggestions cover a deliberately narrow case: a non-top-level single literal
declaration used only within one braced branch of the immediately
following single-branch `if`, with a simple non-calling subject and target. References to
the same name elsewhere in the file reject the suggestion, including condition
and pattern references, later uses, and captures by another closure. This is a
conservative token check, not complete binding or dependency-chain analysis:
unrelated shadowed names and otherwise safe complex cases can prevent a hint.
Effectful initializers are not moved because a branch might not match.

The suggested declaration goes inside an actual branch body. Placing it at the
start of the `if` braces would make it a match target in Oak, not a prelude.
A related constant-condition optimizer fix preserves earlier dynamic targets,
including their side effects; `test/if-target-order.test.oak` checks this on five backends.
Bytecode now continues to the next target when adjacent targets share a body
and an earlier target fails. `test/if-multi-target.test.oak` checks explicit and grouped
arms, booleans, a missing default, target side effects, and an assignment target;
the last case previously returned `[9, 9]` instead of `[8, 9]` in bytecode.
The fixture intentionally retains separate identical arms despite its
`arm-chain` hint, to exercise the compiler's adjacent-body grouping. The
`test/conformance-c-boolean-composition.test.oak` fixture retains nested closure tail calls, an `if`
inside a short-circuit operand, and inline comparison expressions despite
depth hints, because those shapes exercise the C lowering being tested. Before applying even a reported suggestion, review
dependencies and run behavior tests for the relevant backends.

A first bounded pass attempted 348 library/command files and 398 files in the
other Oak source trees. It completed 343 and 392 commands respectively; the
five and six timeouts subsequently completed in separate retry reports without
truncated output. These reports include thousands of diagnostics, including
findings that need semantic review, and can become stale when sources are
edited. Reports in `tmp/` are local generated artifacts, not a claim that every
Magnolia file is hint-clean or that every suggestion is safe.
