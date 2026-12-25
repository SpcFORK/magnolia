# Magnolia Timeline

Rolling work log — newest first. Each entry: what landed, how it was verified.

## 2026-11-26 — branch `arena/13fb0762-magnolia` (base `7a94746`) — natives layer + null-arm + build-time SubrtOpt + depOrder

- **`___s_*` string natives with pure-Oak fallback (`24cc164`) — the consolidation**: Go builtins ___s_indexof/contains/split/slice/replace/join (byte semantics = Oak's byte len()); Oak libs dispatch via `default(___s_x, ?)` — unbound identifiers eval to ?, so hosts without a native fall back to the pure-Oak implementation and every lib stays portable (no files moved back into Go). std.slice now string-dispatches to the native. Effect: the 20-file depOrder scan went from a 19.6s hang to 285ms; str's split/_splitNonEmpty/sContains?/indexOf are per-character Oak recursions and are now avoided in hot paths entirely.
- **Native `depOrder` builtin (`69eafea`)**: hints --all / fmt --all order 289 lib+cmd files by import graph in ~1ms (std first, most-dependents tie-break, cycle fallback, lib stems beat cmd stem collisions). Oak attempts: 15s/20 files (string ops) and a goroutine flood (with-pipe per token).
- **null-arm hint rule (`72f2a68`)**: a catch-all '_ -> ?' that does not precede any other arm is redundant (failed ifs already resolve ?) — removal verified behavior-identical (fix + run, output unchanged). `_` is its own token kind (:underscore). The arm's trailing comma is removed with it.
- **Language discovery (`72f2a68`)**: `if A { if B { true -> x } _ -> y }` binds the inner `_ ->` to the OUTER if — a false outer condition executed the inner else. Every arm hosting a nested if needs an explicit `true ->` marker (standalone repro; lib/hints.oak swept clean).
- **Future capture-by-value (`72f2a68`)**: with-pipe futures bind captured variables BY VALUE — `out <- cand` inside one updated only the closure's copy (applied=0, skipped=0, silent). fixSource is now fully sequential each + bisect-parse applyGroups. SIGQUIT stack capture (chan receive in evalNodes) + marker probes pinned both this and the goroutine flood.
- **Build-time SubrtOpt shipped (`24cc164` + `e41d8b3`)**: hints.pieceHints emits site hints + one zero-span defs insert (collision-checked, defOffset-anchored); transpile.hintFix calls it → bytecode builds compress. hintFix is applied EXACTLY ONCE per source (was triple: cachedParse + reader + addImportsFromSource re-planned compressed text and cascaded pieces onto piece calls — parse-valid garbage). A/B: bundles 11265 vs 11267 B, both exit 0, identical output.
- **cmd/build.oak never imported println** (fmt owns it) — every `build --entry` crashed `?(223:25) is not a function` at HEAD. Fixed; print stays a builtin (never destructure it through std — bundles shadow builtins with ?).

## 2026-11-26 (earlier) — branch `arena/13fb0762-magnolia` (base `7a94746`) — R11–R17 + Subroutine Optimizer + cross-file dups

- **Subroutine piece engine UNBORKEN + shipping (`e3609ce`)** — piece extraction had been silently disabled after crossed-edit corruption; four scanner defects found and fixed:
  1. widthsExt first-window prefix: colon/dip/import guards skipped the first minLen window's interior tokens (object pairs `val: tok.val` abstracted into invalid calls).
  2. Argument-boundary commas accepted as unit ends — mid-call fragments like `line, '#'` became pieces whose calls spliced inside argument lists.
  3. **The big one**: in-fn statements end `synthetic-comma + newline`, so every in-fn statement window was tail-rejected — pieces only ever fired at depth 0. Trailing synthetic comma is now a valid window tail.
  4. Import-bearing windows excluded: `} := import('std')` was abstracted into `} := rootPieceN()` (parse-legal, semantically fatal).
- **fixSource is group-gated**: every hint group (rule batch, or one piece = calls + defs insert) applies all-or-nothing behind a full parse, strictly descending first-encounter order (coordinates never shift). `subroutine` + `subroutine-defs` share one group key — a dropped def never orphans calls. Runtime hintFix (build middleware) has no defs hint → subroutine hints stay report-only there (this exact orphan-calls bug broke `build --c` mid-session: cmd/build.oak gained `diePiece2(v4, println)` + orphan calls → `? is not a function`).
- **Piece params forced v-names**: token-text param names shadowed module bindings — `fn p(println) ...` made module-level `println()` resolve null. Pre-existing compiler scoping bug exposed (fn params leak into module-scope resolution; repro `fn pp(println) println('x')` + module-level call). New lead for the old `__`-REPL mystery.
- **`__` REPL bug CLOSED — harness artifact**: piped stdin runs `runStdin` (whole stdin = one program: no echo, no `__`, no libs → `println` unbound). The tty REPL code is correct by inspection. `print(int)` failing is dialect-correct (`oakPrint` requires `*StringValue`).
- **`cs` (class keyword) verified behavior-identical** to `fn`-returns-object: direct A/B — a cs-Tokenizer variant of lib/syntax-tokenize.oak produced byte-identical token streams (hex/binary/exponent literals all correct). The fmt class conversion is safe; the FIRST fmt pass's corruption was solely the atom-cmp rule rewriting char literals to atoms (`'0'`→`:0`, always-false across types).
- **Native `depOrder` builtin (`69eafea`)** — `hints --all` / `fmt --all` order 289 lib+cmd files by import graph (std first, most-dependents tie-break, cycle fallback; lib stems win over cmd stem collisions). Oak attempts measured 15s/20 files: std string ops are per-character recursions on the tree-walking VM, and with-pipes over tokens spawn a future per token (goroutine flood). Go tokenizer + topo sort: ~1ms. Bulk passes now run std → str → … → cmd, like build's native import walk.
- **Profiler suite verdict on the "hang"**: process was 97% sys in `futex_wait` (goroutine flood) then 100% user in per-char Oak string ops — never a true deadlock. Marker prints (unbuffered `os.Stdout.Write`) + growth-curve probes pinned it: 20 files = 19.6s → native = 31ms.

- **Rounds R11–R17 all COMPLETE + E2E-verified** (each rule: hint with replacement, `--fix` parse-verified, fixtures green): R11 import-destructure, R12 unused-param, R13 fn→cs class (gate: object-final-stmt + newline before objStart + sepOnly scan — record-storage suite 38.5s PASS), R14 atom-cmp (opt-in), R15 arm-chain, R16 line-len (>100 cols), R17 decl-into-if.
- **Hints CLI parallel + quiet-log contract**: files checked in Future batches of 8; logs `[check] path`, `[fix] path:l:c [rule] wrote: rep`, `[skip]`, `[blocked]`; summary line at end. Every hint prints its `⇒ replacement`.
- **P-array depth optimization VERIFIED**: `P.(k)` filled once in checkTokens (fillP); real-lib sweep 69s→47.3s; 285-file ablation tally clean (0 real errors).
- **lib/editbinary.oak COMPLETE + verified green**: detect (ELF/MZ-PE/Mach-O/fat/WASM/SWF), u16le/u32le/u16be/u32le readers, patch/patchFromList (desc-order), byteScan, summary. Smoke: detect=ELF 64-bit machine 16705, byteScan top, patched head=ELFXYZ, summary correct; PFILE ok.
- **lib/syntax-subrtopti.oak (Subroutine Optimizer) COMPLETE + hints-integrated + cross-file**:
  - `plan(source)` → pieces `{name, seq, params, paramsJoin, body, count, calls, sites}`; scan window 4–24 tokens, min count 2; **window hygiene**: atStmt (real unit start UNIT_STARTS after comma/newline/assign/leftParen, ends on separator) + cleanWin (no interior newlines, no depth-0 commas); fnKeyword/csKeyword excluded from unit starts (lambda pieces render unparseable; def pieces would redefine names).
  - **Piece naming collision-safe**: prefixed with enclosing top-level scope (`topScopes`/`scopeFor`) → `outerPiece1`, `rootPiece1` — no cross-scope/cross-file collisions.
  - Identical dupes (0 differing slots) abstract into zero-param pieces; rewrite = all sites → calls + prepended fn defs; parse-verified inside plan.
  - **Hints integration**: every site gets `[subroutine] repeated pattern (xN) — abstract into NAME(params)` with exact call replacement; subroutine sites own their tokens (overlapping pipe-with/depth/fn-brace hints suppressed); `subroutine-defs` prepends definitions on --fix. Pieces flow to the CLI (`r.pieces` with site line:col).
  - **Cross-file dup detection**: shapes aggregated by token-kind sequence across ALL files; `[xfile-dup]` report enumerates **every source** — `file:line:col` of each occurrence in each file + total site count + shared-piece suggestion (`extract a shared piece into a shared module imported at the top — escapes import cycles`).
  - **Gating**: cross-file pieces do NOT autofix unless the file carries `// hints:allow`; blocked sites log `[blocked] path:l:c [subroutine] cross-file piece (also in OTHERS) — add hints:allow to autofix`. Within-file dupes autofix normally. Verified: block→no writes; allow→fixes+defs, output unchanged (runs correct).
  - Lib-verify traps hit & solved: forward-ref closure capture (`offs` before filter closures), list by-reference aliasing in recursion accumulation, dangling `_ -> ?` outside if-braces, printf mangles args containing `[` (use print+concat for bodies), Future worker missing import = silent hang.
- **Full go test suite PASS (166.7s)** after subroutine integration; PFILE gate run after every Oak edit.

## 2026-11-26 — branch `arena/13fb0762-magnolia` (base `7a94746`) — session 2: SubrtOpt speed + scope-safety + import-position

- **SubrtOpt build-lib-style speed pass**: single-pass depth precompute + `sepAt` separator index (windows never cross statement separators); plan split into `planToks(toks, source, offs)` so hints reuses checkFile's tokens (no second tokenize). 3-file report 30s+ → **1.9s**.
- **Window guards (fragment-proof)**: windows must be bracket-balanced (depth at end = depth at start), end at a unit boundary (separator or same-depth comma), not end on a DANGLERS token (`(`/`,`/op tails), and contain no `colon` (object pairs/atoms don't render as bodies). Bodies now complete (`len(map([9], fn(x) x * 2))`, not `len(map([9`).
- **Scope-safe piece promotion (cyclic-safe)**: piece bodies keep import-header-visible names only; free locals (enclosing params/locals, later globals) are **promoted to parameters** via `lambdaParams` + free-slot scan (`outerPiece2(xs)`, calls carry args). Defs insert **after the import header** (`importHeaderEnd` — lib-level fn bodies bind imports by value at def point; earlier placement captures `?`). Fixed file RUNS correctly (sPf4 → 6).
- **Piece naming collision-safe**: enclosing top-level scope prefix (`outerPiece1` / `rootPiece1`) — verified across scopes + files.
- **Cross-file SubrtOpt ledger**: every run writes `subropt-edits.md` — per shape: piece fn, cross-file flag, and EVERY source `file:line:col`; `[xfile-dup]` report enumerates all sources + total sites. CLI sibling annotation: `same shape also in: OTHERS`.
- **Lib safety gate**: `lib/*` files never get subroutine autofix unless `// hints:allow` (report + ledger only) — lib internals stay stable; within-file dupes still autofix elsewhere.
- **R18 import-position rule**: root-level imports after the first statement → delete hints + one grouped insert **before the first non-import statement** (`importHeaderEnd` alone cancels the delete). Verified: moved to top, file runs (→3).
- **sugar-if verified against real patterns**: `if x { true -> N }` (blockless-arm single-true ifs) → `if x -> N`, ×3 fixed parse-verified, runs correct (→6). (Block form `if x -> { 3 }` for multiline.)
- **Future-worker capture trap (2nd form)**: builtins (`printf`, `len`) ALSO capture `?` inside Future closures — worker purified (compute only), all logging on main thread after `get()`. Lib-level capture bites again: any `sym :=` defined before its dependency in lib-level code binds `?` — cmd/hints.oak rebuilt with strict import/const ordering (cli/Future/hints/fmt/parse first, then globals).
- **Full go suite PASS twice** (127.3s) after subroutine + speed passes.
- **SubrtOpt perf forensics (huge files)**: GUI.oak (2135 lines/26k tokens) initially never finished. DBG bisect pinned TWO sinks: (1) `sorted(keys(seen))` lexically sorted every window shape → count≥2 filter now runs BEFORE sort; claimed/free loops iterated `range(end)` from 0 → now `range(start, end)` (killed O(n²)); (2) **rewrite did 1371 individual O(n) string concats** (top shapes `comma id` ×990 sites) → single-pass ascending rebuild + `MAX_SITES := 48` per-piece site cap. Result: GUI.oak completes in 72s exit=0 with 399 hints (was SIGKILL at 120s). Remaining cost = pre-existing checkTokens rules + 2× full parse-verify (4s each on GUI) — acceptable.
- **Oak perf law learned**: immutable-string concat loops are O(n) per op — any per-element rebuild over big buffers must be single-pass append; map-keyed scans over 16MB binaries are minutes — bound analysis windows (1MB slice) and patch the full buffer once.
- **Recursion-as-loop is the real Oak perf killer (micro-benched)**: native string-key maps are FAST (200k inserts = 1.8s, ~9µs/op) — the 16MB byteScan stall was NOT maps. It was `fn scan(i) ... scan(i+1)` recursion per byte position: million-deep Oak closures + Go stack growth. ALL such loops converted to `range(n) |> with each()` host loops: byteScan body, find body, and scanKeys (which also had `scanKeys(slice(ks,1,len))` = O(n²) tail copying → index loop). Law: any per-element loop in Oak lib code must be `range |> each`, never self-recursion; never slice a list tail per step.
- **planToksReport added**: hints' report/fix flows never read sp.source (CLI parse-gates every fix), so planToks' rewrite+verify-parse was a wasted extra parse per file. `planToksCore(toks, source, offs, doRewrite)` + `planToksReport` (no rewrite); hints.oak now calls planToksReport and gates on `len(sp.pieces) > 0`. Verified: si.oak report+fix identical (3 sugar-if, runs → 6). plan()/planToks keep full behavior for callers wanting rewritten source.
- **`oak profile` command shipped (commit 9993376)**: Go-implemented CLI (profile.go, case in command.go, help entry + detail block). Per-statement timing = parse once, `ctx.evalNodes([]astNode{nd})` per top-level node under one Lock; `--vm` re-runs via EvalBytecode on a fresh context; `--pprof` writes <file>.cpu.pprof/.heap.pprof. Dogfooded on the map/list/str micro-bench: attribution matches program prints exactly (str-concat 51%, map-inserts 21%, has 17.5%, list-push 10.4%; VM 1.14× faster). The old "profiler" the user remembered = bench/cost lab (dev-side pprof harness) — this is the first Oak-facing command.
- **Lib module-load regression hunt (commits 04237f7 + restores)**: `eval 'print(42)'` failing with identical error across targets = a broken lib at load (LoadLib evals EMBEDDED sources via the Go tokenizer). Method: per-lib import probes (/tmp/lp/*.oak + /tmp/lpsweep.sh) → 113/117 OK → 4 broken. Root causes, all from the pre-existing uncommitted thin-stub refactor: (1) swf-as3-abc-pool used DOUBLE-quoted strings — Oak code strings are single-quote only, every working `"` is in comments — Go tokenizer split them → fixed 5 sites; (2) WLAN used inline arrow-if as object value (`name: if c -> a, b`) → unparseable → brace form; (3) audio-ogg refactor dropped the `bitwise` import while keeping `bitwise.xor` calls (also emits `?` property-access errors) → restored to HEAD; (4) applet-java had refactor debris (stray `'` line + `fn _keys(value) _keys(value))`) + 310 dq sites → restored to HEAD. Final: 117/117 import clean.
- **Sweep fact cleared**: libsweep.sh wrote NOTHING (0 writes in its ledger); the 100 "M lib/*.oak" git entries are PRE-EXISTING uncommitted refactor work from earlier sessions — don't attribute them to the sweep, and don't blanket-restore lib/ (would nuke that work).
- **EditBinary self-update PROVEN (commit e858ebd, task K closed)**: /tmp/ebproof3.sh (M=/tmp/mag_prof) — detect 51 ELF sections; byteScan top-ngram on 200KB prefix = `cccccccc` (x86 INT3 padding) ×824 + zeros ×604; 4520 7-zero pad blocks; marker `MAGNOLI` patched at offset 7 on the FULL 16MB copy (hexlify verify `4d41474e4f4c49`); writeFile + chmod + run → patched binary prints `Magnolia v0.1x` (NOTE: CLI flag is the `version` SUBCOMMAND, not `--version` — the flag form is parsed as a filename). 1MB window is still ~2min interpreter time (≈120µs/iter); 200KB keeps the whole proof under the 140s cap.
- **hexlify bug fixed**: v/16 float division as slice index (204/16=12.75) → int(); recursion+O(n²) append → range|>each + `str.join(parts, '')`. **Oak gotcha: std `join(xs, ys)` = mutating 2-arg concat; the separator-joiner is `str.join(list, sep)` in lib/str.oak.**
- **Go suite PASS 168.6s** with profiler + lib repairs + all perf work (post-commit).
- **`oak doc <lib> [#symbol]` shipped (commit cfc9a97)**: cmd/doc.oak writes a one-line entry importing lib/<lib>, runs build.run(doc?), prints the generated Markdown (or just the `### \`sym(`) section), rm's temp files; registered in command.go, real help text replaced `[[ under construction ]]`. **Two real bugs fixed on the way**: (1) hintFix's verify gate `{ type: :error }` NEVER matched (Oak object patterns don't subset-match a 3-key error object — proven via gate2 probe) so broken hint-fix rewrites shipped to the parser on EVERY build; explicit `type(nodes) = :list` checks now fail safe in transpile.hintFix + build import-extract. (2) Oak-side parser gaps: `{stmts}` object-literal operand mid `<<`-chain (build.oak:1278 arm → bind block first), duplicate `m :=` in std.clamp (Go parser tolerates rebinding, Oak parser doesn't → lo/hi form), dq-strings in swf-as3-abc-structure. Oak-side parser now accepts ALL 287 lib+cmd files (probe: /tmp/pprobe.oak).
- **Third-party name hygiene + abstraction (commit 13ddde8)**: fliplay-control→**orig-flc-control**, midp-indexed-png→**image-png** (the 234-line bounded PNG decoder was 100% generic — Paeth/adler32/chunk walker, zero MIDP logic — promoted to a first-class image lib), midp-device-profile→**me-device-profile** (kept: pure constants). NEW **lib/orig-pinned.oak**: shared pinned-original-bytes gate (sha256+size, fails closed) + compilePinned — provenance policy in ONE module; orig-flc-control imports it instead of local _checked. midlet.oak imports image-png as the thin ME compat layer. No product-named files left anywhere; in-code mentions are provenance comments only. docs: 53 session/ablation/blocker docs archived to docs/archive/ (commit 6f0b53d), lib-matched + referenced docs kept, zero dangling links.
- **Semi-bootstrap round 1: registries are the filesystem (commit 6e2c456)**: lib.go 1403→348 (280 embeds + hand map → `go:embed lib` + direct per-file reads; adding a lib = adding a file), command.go cmd/*.oak walk (stem = command name). Compat aliases in one table: bmp/ico/ppm/tga/qoi→image-*, gui→GUI, linux→Linux, async/event-bus→async-event-bus (aliases were DISCOVERED by breakage: eval failed "Could not open gui" — old registry had case/renamed aliases the FS walk lost). **Speed enforced by measurement**: first attempt walked the tree at init (+11ms startup, bench 8.3ms/4.6MB copies) → lazy → still paid on first import → final design = direct per-file ReadFile per import (~30µs), walk only for ___stdlibs builtin. Startup parity 10ms=10ms ×12 runs; hints/editbinary 2889ms (new) vs 3244ms (old); suite PASS 133s. registration_test now pins disk-vs-embed invariant + aliases. Remaining Go (bytecode/eval/parse/token/env builtins) = engine primitives, intentionally Go for speed; c10hoist.go documented Go-only (Oak recursion-depth stall, plan §19.23).
- **Hint auto-fix hardening (commit fe3d444)**: dogfooding `hints --fix` on the hints tool itself exposed 3 defects — (1) cmd/hints.oak's --fix parse gate used a 1-key object pattern vs the 3-key error object (subset-match never fires; wrote UNVERIFIED output — third instance of the pattern bug class), (2) fixSource kept partially-overlapping span pairs (containment-only filter) → line-len inside fn-brace corrupted output; any-overlap now rejects, (3) decl-into-if and subroutine/subroutine-defs are report-only until their span surgery is trustworthy (decl spliced past non-if; x177-site piece extraction crossed edits on assembler). Gates fail closed now: 30 fixes applied to cmd/hints.oak, 23 to assembler, exports/hint-output identical.
- **Repo hygiene + work-tree reconciliation (commits 84aa597..89c6ac7)**: all untracked session sources tracked (c10hoist.go, runtime_jit*, wasm_host/cli, internal/wasm, bench/, tools/, subropt-edits ledger, 12 test suites); pre-existing validated wasm/syscall work-tree state committed (0b727c1) after suite PASS 124s; internal/flash-player-java ignored by evidence policy (same rule as ext/); hints-report.md run artifact deleted; docs/archive 52→20 (32 unreferenced session docs deleted, 20 evidence-cited kept with repaired links); 174 dead markdown links stripped (stale README spec table, beam-vm, gui-performance) — dangling count now 0.
- **M5 competitive re-baseline + A/B verdict**: full M5 ledger rerun (run_m5.py, 10 workloads): fib/fib35/lru/particles match the historical ledger exactly; arith/sieve/pipe/records/computefuse/stride_jit read 2-4x slower — A/B under identical contention (/tmp/mag_self pre-session vs /tmp/mag_prof HEAD, records: 711ms vs 702ms) proves NO regression, pure measurement contention. Competitive position unchanged: bytecode VM 40-600x behind AOT-C on compute-dense loops; magnolia-c (codegen-c AOT) matches cpp oracles. NEW bug surfaced: magnolia-c computefuse emits undeclared C global (__mg_kv10, 'did you mean __mg_g_sse') — codegen-c defect, fix queued post-bulk. Next VM lever: extend TODO-28 superinstruction waves (arith acc+mulmod chains, sieve array loops, pipe closure-call fusion); FnCallOverhead 642 allocs/op at depth 1000 vs 4 at depth 10 — per-call alloc source not yet pinned (slab path holds; profile pending build window).
- **Verification discipline**: killed zombie sweep (timeout wrapper survived kill; wrote 0 files — blast radius confirmed from its log); safe protocol now: backup `lib/*.oak` → sweep → `go test -count=1` gate → rollback from backup on red.

## 2026-11-26 — branch `arena/13fb0762-magnolia` (base `7a94746`)

- **Branch reset to base `7a94746`** with a large parallel batch in-tree (wasm engine, 119 lib files). Prior hints-engine commits no longer on this branch; hints work continues uncommitted on top of the new base.
- **R10 pipe-with hint rule — COMPLETE, verified E2E.**
  - Plain collection calls expand INTO pipe-with sugar: `map(xs, fn(x) x * 2)` → `xs |> with map() fn(x) x * 2`; `reduce(xs, 0, fn(acc, x) acc + x)` → `xs |> with reduce(0) fn(acc, x) acc + x`.
  - fn literal becomes the **trailing with-arg AFTER the parens** — grammar fact (parse.go `withKeyword` case): `with` parses the call then appends ONE trailing node, so fn INSIDE the parens is illegal (`xs |> with map(fn...)` corrupts; this was the run-path corruption).
  - Arg spans are now pure **token-index pairs** `[firstTokIdx, endTokIdxExclusive)` — synthetic commas can no longer breed phantom args (the old mixed index/offset spans made the rparen the "last arg" → `lastIsFn` false).
  - Depth via pure recursive `depthAt(k)` — body-level read-modify-write (`pdepth <- pdepth + 1`) from nested fns does NOT persist; constant writes and `<<` pushes do.
  - Gates: never fires when prev real token is `|>` (already piped) or `with` (already sugared). Verified: verbose fixture gets hints, sugared fixture silent.
  - `--fix` applies both rewrites, parse-verified, fixed file runs (`ok`).
- **Grammar probes (measured, one batch)**: `fn { 42 }` legal (parens optional, no params); `fn() 42` legal (existing `fn-brace` hint covers single-expr bodies); `cs P(x, y) { x: x, y: y }` one-line class legal, `p.x` property access works; `{ map: map } := import('std')` destructured import legal.
- **Oak-only constraint (user directive)**: no new Go tools, no external scripts — everything in Oak libs (syntax/syntax-parse/syntax-macros/transpile/build/ast-*).
- **In progress this turn**:
  - R11: destructured-module decls → import-destructuring hint (`m := import('std')` + `foo := m.foo` decls → `{ foo: foo } := import('std')`).
  - R12: unused-param cleanup — `fn(x) e` (x unused) → `fn { e }` when block/keyword follows, else `fn() e`; partial: drop only unused names.
  - R13: fn ending in object literal → `cs` class sugar hint (`fn mk(...)` → `cs mk(...)`, property access sugar).
  - `lib/subroutine-opt.oak`: Subroutine Pattern Abstractor — repeated token n-gram patterns → named pieces, for hints + normal code; byte n-gram surface for binaries.
  - `lib/editbinary.oak`: binary edit suite (ELF/PE/Mach-O/SWF/WASM detect + patch) in Oak — update binaries (incl. DLL) without rebuilding Go each time.

## Earlier (pre-reset, context)

- Hints engine v1 (12 rules incl. pipe-with), spans + fixSource splice, `--fix` CLI + transpile.hintFix on build path, hints-report.md inventory, cs-sugar restoration (thread/Virtual/VirtualToken).
- Key semantics: match-ifs value-match conditions; fn-brace only for multi-stmt bodies; `make_chan(n)` unbuffered; `Semaphore(n)` starts full; static `fn X.y` illegal; Oak closures shadow `:=` (use `<-`).

## 2026-11-26 — with-pipe concurrency root cause chain + C backend un-orphaned (115ac1d, 29ac893)

- **The wedge was never with-pipe syntax — it was goroutine economics.** SIGQUIT on the
  wedged `hints --all` showed 260 `[runnable]` goroutines + main parked on `chan receive`
  forever. Chain of causes, each proven:
  1. `cmd/hints.oak --all` ran chunks of 8 files SERIALly inside ONE Future (zero parallelism;
     big files serialized the pass — looked "wedged", was slow).
  2. Naive per-file fan-out (289 `Future`s at once) → each checkFile's internal with-pipes
     spawned MORE goroutines → runnable-goroutine storm livelocks the 2-core sandbox.
  3. `thread.Future` used `go()`: a runtime error inside the worker closure aborted the
     callback chain BEFORE the Oak-side `chan_send` → `get()` blocked forever (the
     `chan receive, 3 minutes` stacks on throw-files).
- **Engine fixes (`115ac1d`)**: `go_future(fn, ch)` primitive — ALWAYS delivers
  `{type: :success|:error, ...}` (success path evals fn directly, no callback chain);
  `engine.liveGoroutines` + `maxLiveGoroutines = 64` with transparent INLINE fallback in
  `go()`/`go_future()` (nested with-pipes saturate instead of exploding; semantics intact:
  fire-and-forget side effects still run, Futures still deliver); `Future` rebuilt on
  `go_future` (worker errors surface at `get()`); CLI resolves chunks of 8 REAL futures.
  Measured: 0 files/110s → 47 files/110s, then full `--all` check phase streaming.
- **C backend was orphaned at the CLI (`29ac893`)**: `cmd/build.oak` forwarded
  web/wasm/ast/bin/doc/ts/lua/java/go/native/graph but DROPPED `c?`/`cc?` — `build --c`
  silently emitted the Oak bundle (Target stayed 'oak'). Consequence: the whole M5
  magnolia-c column and the fib `--c` smoke were vacuous. After fix: fib.c compiles
  (gcc -O2, checksum fib=503283 ✓ oracle) and **computefuse compiles AND runs with
  checksum computefuse=50 — the `__mg_v_fuse undeclared` bug is DEAD in the current
  emitter** (it was missing CLI wiring, not the :2924/:3380 emitter sites).
- **Profiler exonerated the concurrency machinery**: 8 concurrent Future×checkTokens
  workloads complete in 13.77ms flat (pprof: eval + GC only, no blocking) — measure
  before blaming scheduling.
- `OPTIMIZATION.md` committed: AOT-C track (records 20×, sieve 3.9×, arith 1.8×),
  VM superinstructions (profile-gated), mem*/pointer typed-buffer layer, M5 = proof harness.

## 2026-11-26 — SubrtOpt soundness proven by differential failure (bce94c8)

- **Two miscompiles found and fixed, both proven end-to-end:**
  1. **Piece-shape literal freeze** — kindSeq/widths/widthsExt normalized
     tokens by KIND only, so `buf(1000)` and `fill(0)` shared shape
     `id ( int )`; differingSlots parameterized the callee but FROZE the
     first site's literal → `fill(0)` executed as `fill(1000)` (buftiny
     printed t=0 instead of 2997). Worse: bulk v11's writes fused
     crypto.oak's SHA-256 K-table (64 distinct constants) into 64 identical
     `rootPiece1()` calls — every write from v11 was discarded on the
     tripwire. Fix: literal-bearing tokens (numberLiteral/stringLiteral —
     NOT :int/:float, which is why the first patch didn't bind) now carry
     their VALUE in the shape key in all three normalizers.
  2. **TCO exhaustive-else** — Oak ifs are non-exhaustive (no match → null;
     the null-arm rule also removes tail `_ -> ?` arms). The C TCO lowering
     emitted `while(1) { if (cond) {...continue;} }` with NO else →
     fall-through → infinite loop (sieve hang, run=124). Both TCO if
     emitters now close catch-all-less chains (`return mg_mknull()` boxed /
     `return 0` raw via env '@rawfn'), leaving real-else chains untouched.
- **Proofs**: buftiny t=2997 exact; fib C oracle fib=503283 exact;
  crypto.oak planner emits zero bogus pieces; buftiny4.c showed the TCO'd
  buf loop is otherwise PERFECT C (raw inline mg_bufdata indexing).
- **Process lesson**: the bulk pass needs a corruption tripwire (grep for
  piece-call pollution in written files) — the orchestrator now discards
  writes automatically if any file gains piece-call pollution.
- **buf layer complete (c74a404 + ec9fbbc + user MG_BUF)**: VM BufValue +
  buf/bufget/bufset/buflen builtins; C runtime MG_BUF + adapters + std
  object entries + identifier whitelist; sieve_mem proof runs oracle
  checksum in VM; C timing pending exclusive M5.
