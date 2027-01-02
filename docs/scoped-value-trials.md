# Scoped-value call-site trials

The four forms in [builtin macros](builtin-macros.md) were trialled in
`bench/scoped-value-trials.oak`, not mechanically introduced throughout the
library. `test/scoped-value-trials.integration.oak` exercises both sides
against success, failure and representative invalid data. It checks observable
values, fallback/parser call counts, and returned input identity where relevant;
it is not a proof for every possible caller. The fixture matches in native
tree and bytecode, generated JavaScript and generated Go. The independent
builtin binding suite covers additional laziness, null/empty and scoping cases.

* **`let_value`** wraps the parsed value in `foreign-files.decode`. It removes a
  local assignment but adds a closure and helper; the original is clearer.
* **`if_present`** models the null-or-entry lookup in `gui-image-store.resolve`.
  The real `find` returns only null or an object, so the branches match there.
  A proposed production migration was reverted after measurement. This is not
  a general replacement for `x = ?`: Oak compares empty `_` equal to `?`, but
  `if_present` intentionally treats `_` as present.
* **`tap_value`** wraps the mutable `seen` list in CSV header checking. The
  result is discarded because the original code needs only the side effect;
  it adds syntax without helping the existing implementation.
* **`recover_result`** models application fallback around the actual
  `config-files.load` result. It makes error-only recovery explicit and
  preserves success, so is potentially useful in result pipelines. It also
  rejects malformed inputs, unlike the minimal old fallback, and the recovery
  must return the desired whole result; it is not a drop-in for arbitrary code.

## Measurements

`bench/bench-scoped-values.oak` warms each helper, interleaves comparison order,
and prints checksums. These measurements preceded the move of checked CSV
loading into `data-csv`, so rerun
before applying the CSV figures to the current call path. Three sequential
fresh-process runs on the same sandbox,
with `magnolia --no-hints` and `-b`, gave the following **median milliseconds**
for 2,000 calls (500 for CSV), excluding process startup, parsing and expansion:

| Trial | Tree old / new | Bytecode old / new |
| --- | ---: | ---: |
| let / foreign decode | 12.1 / 59.1 | 8.5 / 49.8 |
| present / entry lookup | 6.3 / 43.9 | 4.6 / 32.6 |
| tap / CSV headers | 26.5 / 38.9 | 22.8 / 34.4 |
| recover / fallback | 11.0 / 47.7 | 3.3 / 37.9 |

Every paired checksum was 2,000 (500 for CSV). These are short, isolated
fragments, not end-to-end workloads, and are sensitive to scheduling, GC,
backend and data. Actual I/O or parsing may dominate. They show no performance
case for these migrations, not a universal cost model. No startup, memory or
other-backend performance comparison was made. The practical recommendation is
to keep the forms experimental: consider `if_present` and `recover_result` for
clarity in cold paths after checking semantics; prefer ordinary locals and
statements for the measured `let_value` and `tap_value` examples. Reassess
helper/closure costs before recommending permanence.
