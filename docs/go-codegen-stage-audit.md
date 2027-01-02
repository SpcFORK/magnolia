# Generated-Go stage audit

Closeout working-tree audit after C19; 66 `test/*.test.oak` entrypoints.
Each stage has a 30-second deadline. Timed-out programs are **not** passes.
No program in this sweep was executed: compilation is not semantic validation.
Explicit-oracle execution coverage is in `test/go/codegen_go_conformance_test.go`,
`test/go/codegen_go_records_test.go` and `test/go/codegen_go_deforest_test.go`.

Reproduce (after building a fresh Magnolia binary):

```sh
python3 bench/go_codegen_smoke.py --magnolia /tmp/magnolia --output /tmp/go-audit --timeout 30
```

The command deliberately exits nonzero when any stage fails or times out.
It writes per-stage logs and incremental `results.json` outside the checkout.

## Counts

- transpile: 2 fail, 62 pass, 2 timeout.
- compile: 45 fail, 17 pass.

## All entrypoints

Diagnostics below are representative first compiler messages, not a claim
that fixing the first diagnostic resolves every error in that bundle.

| Entrypoint | Transpile | Native compile | First diagnostic / disposition |
|---|---|---|---|
| Linux | pass | fail | undefined: addr; undefined: memread |
| VirtualToken | pass | fail | syntax redeclared in this block; other declaration of syntax |
| ai | pass | fail | undefined: sin; undefined: cos |
| applet | pass | fail | undefined: path |
| ast-ir | pass | pass | Not executed |
| ast-targets | pass | fail | undefined: key |
| async-event-bus | pass | fail | nil is not used; undefined: EventBus |
| audio | pass | fail | undefined: sin; undefined: cos |
| bitwise | pass | pass | Not executed |
| bmp | pass | pass | Not executed |
| build | fail | not attempted | Parse error at build:1279:47: Unexpected token pushArrow [1279:47], expected comma |
| class | pass | fail | nil is not used; undefined: Empty |
| cli | pass | pass | Not executed |
| codegen-common | pass | pass | Not executed |
| compression-ans | pass | fail | freqs redeclared in this block; other declaration of freqs |
| compression | pass | fail | syntax error: unexpected := in argument list; possibly missing comma or ) |
| crypto | pass | fail | nil is not used; undefined: Pool |
| data-formats | pass | fail | undefined: float |
| dataprot | pass | fail | nil is not used; undefined: Pool |
| datetime | pass | fail | nil is not used; undefined: Pool |
| debug | pass | fail | undefined: atom; nil is not used |
| fmt | pass | pass | Not executed |
| go-native | pass | fail | undefined: env; undefined: eof |
| go | pass | fail | undefined: ___runtime_go_version; undefined: addr |
| gpu | pass | pass | Not executed |
| gui-fonts | timeout | not attempted | 95-module GUI bundle exceeded transpile deadline |
| gui-lighting | pass | fail | undefined: memread; undefined: cos |
| gui-native-win | pass | pass | Not executed |
| gui-raster | pass | fail | undefined: cos; undefined: sin |
| gui-shader | pass | fail | undefined: float; undefined: memread |
| gui | timeout | not attempted | 95-module GUI bundle exceeded transpile deadline |
| http | pass | fail | decoded redeclared in this block; other declaration of decoded |
| ico | pass | pass | Not executed |
| import-ext | pass | fail | undefined: ___runtime_go_version; undefined: rm |
| json | pass | pass | Not executed |
| macro | pass | fail | undefined: ___runtime_go_version; syntax redeclared in this block |
| math | pass | fail | undefined: float; undefined: sin |
| md | pass | fail | lines redeclared in this block; other declaration of lines |
| mermaid | pass | fail | nil is not used; undefined: Pool |
| mg | pass | pass | Not executed |
| msgpack | pass | fail | invalid NUL character; invalid UTF-8 encoding |
| obj | pass | fail | undefined: face; undefined: ln |
| pack | pass | fail | invalid UTF-8 encoding; invalid NUL character |
| path | pass | pass | Not executed |
| ppm | pass | pass | Not executed |
| qoi | pass | pass | Not executed |
| random | pass | fail | nil is not used; undefined: Pool |
| rmqr | pass | pass | Not executed |
| shell | pass | fail | OakValue(func() OakValue {…}()) (value of interface type OakValue) is not used; undefined: ___runtime_go_version |
| sort | pass | fail | nil is not used; undefined: Pool |
| std | pass | fail | syntax error: unexpected := at end of statement; invalid NUL character |
| str | pass | pass | Not executed |
| syntax | pass | fail | undefined: eof; undefined: float |
| syntaxfmt | pass | fail | OakValue(__oak_acc(t, "eq").(OakFn)("formatContent: simple if", formatContent.(OakFn)(__oak_add(__oak_add(__oak_add(__oak_add(__oak_add(__oak_add("if x {", nl), "true -> 1"), nl), "_ -> 0"), nl), "}")), __oak_add(__oak_add(__oak_add(__oak_add(__oak_add(__oak_a |
| syscall | pass | fail | undefined: utf16 |
| tga | pass | pass | Not executed |
| thread | pass | fail | counter redeclared in this block; other declaration of counter |
| transpile | pass | fail | undefined: float |
| ui-surface | fail | not attempted | Parse error at style-bake:588:2: Unexpected end of input, expected branchArrow |
| vfs-bundle | pass | fail | syntax redeclared in this block; other declaration of syntax |
| video | pass | fail | nil is not used; undefined: Pool |
| virtual | pass | fail | undefined: ___runtime_go_version; syntax redeclared in this block |
| web-pipeline | pass | fail | undefined: memread; undefined: float |
| websocket | pass | fail | undefined: ws_dial; undefined: ws_send |
| windows | pass | fail | undefined: addr; undefined: memread |
| writes | pass | fail | undefined: addr; undefined: memread |

## Original 13 transpile failures

**Nine** original failures now transpile: ast-ir, data-formats, go-native,
go, gui-lighting, gui-raster, mermaid, obj and std. build and ui-surface
still fail; gui-fonts and gui time out.
ast-ir now compiles. The other newly transpiled bundles still have native
compile blockers; they are not marked complete.

- `build`: parser precedence around the Java `whileExpr` renderer,
  `lib/build.oak:1279` (`pushArrow` after a block operand).
- `ui-surface`: parser reaches EOF expecting a branch arrow in
  `style-bake:588`.
- `gui-fonts`, `gui`: 95-module bundles exceed the configured deadline.
  Their earlier renderer failure is not proven fixed by a timeout.
- Native compiler diagnostics expose additional debt: missing host bindings
  (memory, threading, platform APIs), class lowering, declarations/hoisting
  and name conflicts. These are separate from the thirteen original
  transpilation failures and remain open.
