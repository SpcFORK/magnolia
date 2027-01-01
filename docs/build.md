# Build Library (build)

> **Builder's JVM input and reverse adapter:** `magnolia build --entry FILE.class|FILE.jar|FILE.java|FILE.html|FILE.jnlp --output APP.oak|APP.js|APP.html|APP.java` dispatches to Magnolia's verified [applet workflow](applet.md) and reusable [Oak VM-library transition layer](jvm-vm-libraries.md). `.java` uses a bounded Oak-only subset (`--java-backend oak`) or isolated build-time `javac` (`--java-backend javac`); final Oak/JS/HTML does **not** require a JVM. Builder owns the Oak→JS bundling via a virtual in-memory entrypoint. `magnolia build --entry EDITED.oak --output NEW.class|NEW.jar` performs **checked, same-layout bytecode reassembly**; `.jar` needs an embedded original JAR and edited signed archives are rejected. This is not a general Oak/Java compiler. `--no-optimize` is recommended for editable Oak. The native Oak applet emitter remains specialized because the generic Oak renderer misrenders this generated runtime. `magnolia build coverage --entry FILE.class|FILE.jar [--json]` scans **all** input methods, not only a chosen entry; its clean result is not JVM parity. Ordinary Oak builds are unchanged; no full JVM/AWT support is implied. See the [staged JVM compatibility plan](applet.md) for the mediated Transpile/Eval/Build/Compile route contract and acceptance gates.

```sh
magnolia build --entry test/fixtures/HelloMain.java --java-backend oak \
  --args '["Ada"]' --output /tmp/Hello.oak
magnolia /tmp/Hello.oak
magnolia build --entry test/fixtures/LibraryMain.java --java-backend javac \
  --args '["Oak"]' --output /tmp/Library.js
node /tmp/Library.js
# Edit a named [opcode, operand, reference] method instruction in Oak made
# from an unsigned JAR, then ask the same Builder for a new, unsigned JAR.
magnolia build --entry test/fixtures/EditableMain.jar --output /tmp/Editable.oak
# Save an edited copy as /tmp/Edited.oak (see the applet guide for the exact instruction).
magnolia build --entry /tmp/Edited.oak --output /tmp/Edited.jar
```

`import('build').run({entry: 'virtual.oak', source: editedOakText, output: 'New.jar', inMemory?: true})` returns new bytes without staging a file. `api.restoreOak` still restores the exact **original** archive, while `api.recompileJar` makes a new one from checked edits. Repacked ZIP32 containers preserve resource contents and the manifest, not compressed container bytes or signatures. The [`jvm-vm-libs.oak` allowlist](jvm-vm-libraries.md) checks external methods, fields and constructors in both the verifier and runtime. The same linked image now handles bounded `invokeinterface` and transitive user-defined interface membership; default methods and unsupported APIs fail explicitly.

## Overview

`libbuild` is Oak's compiler and bundler, transforming Oak source code into standalone executables or JavaScript bundles for various target platforms.

## Import

```oak
build := import('build')
{ configure: configure, compile: compile } := import('build')
```

## Features

- **Multi-target compilation**: Oak native, JavaScript (web), WebAssembly, AST JSON, bytecode binary, TypeScript, Lua 5.4, Java 17+
- **Documentation generation**: Auto-generate Markdown API docs from source
- **Module bundling**: Combines multiple Oak files into single output
- **Dependency resolution**: Automatically includes imported modules
- **Virtual filesystem**: Embeds resources into executables
- **Transpiler middleware**: Pluggable AST-to-AST transpilers
- **Constant-fold optimizer**: Optional compile-time evaluation
- **Minification**: Optimizes output for production
- **Tree shaking**: Removes unused code

## Builtins in bundled modules

The builder includes public runtime builtin names in a module's exports unless
that module declares the name itself. This lets bundled imports use values
such as `std.len` or `math.pow` without source-level capture aliases. Explicit
local declarations, including `?`, win. Capability support still differs by
target: JavaScript has host-specific stubs and the C target currently exposes
some host-only builtins as `?`. Internal `___` hooks are not covered by this
public export list. First-class `import` in a generated bundle can resolve
included modules; it does not make dynamically named modules discoverable at
build time. Relative dynamic imports are not generally portable. Generating
these exports increases bundle size; this is not yet optimized away.

## Functions

### `configure(config)`

Configures the build system with compilation options.

**Parameters (config object):**
- `entry` - Entry point file path (required). Oak probes `.oak`, `.ok`, `.mag`, `.mg`; supported JVM inputs dispatch to the applet adapter
- `source` - Optional Oak entry source string; use `entry` as its virtual filename, without staging a file
- `inMemory?` - Return `{type: :ok, value: bundle}` without writing the output file
- `applet` - JVM input settings: `entryClass`, `classFiles`, `javaFiles`, `javaBackend` (`auto`/`javac`/`oak`), `javacPath`, `javaRelease`, `params`, `options`, `adapterPath`, `embedOriginal?`, etc. (see [applet guide](applet.md))
- `output` - Output file path (required)
- `web?` - Compile to JavaScript (boolean)
- `wasm?` - Compile to WebAssembly (boolean)
- `ast?` - Emit bundled AST as JSON (boolean)
- `bin?` - Emit compact bytecode binary `.mgb` (boolean)
- `doc?` - Generate Markdown API documentation (boolean)
- `ts?` - Compile to TypeScript (boolean)
- `lua?` - Transpile to Lua 5.4 (boolean)
- `java?` - Transpile to Java 17+ (boolean)
- `go?` - Transpile to Go source (boolean)
- `c?` / `cc?` - Transpile to C11 source; `cc?` also compiles it with the system `gcc` (boolean)
- `native?` - Native executable via the IR compiler and linker for the host OS/arch (boolean)
- `graph?` - Mermaid dependency graph of the import tree (boolean)
- `includes` - List of additional modules to include
- `includeVFS` - Files to embed in virtual filesystem
- `optimize?` - Enable constant-fold optimizer (boolean, default: `true`)
- `transpile?` - Enable transpiler middleware, including the build-time hint fixes (boolean, default: `true`)
- `transpileVerbose?` - Verbose transpiler logging (boolean, default: `false`)
- `transpilers` - List of extra transpiler objects to register
- `log` - Logging function (default: `printf`)
- `abort` - Error handler function

> Target flags are mutually exclusive — only one may be set at a time. If none is set, the default Oak native target is used.

```oak
{ configure: configure } := import('build')

configure({
    entry: 'src/main.oak'
    output: 'dist/app.js'
    web?: true
    includes: ['lib/utils.oak', 'lib/helpers.oak']
    includeVFS: 'assets/'
})
```

### `compile()`

Executes the build process based on configuration.

```oak
{ configure: configure, compile: compile } := import('build')

configure({ entry: 'main.oak', output: 'out.js', web?: true })
compile()
```

## Build Targets

### Oak Native (default)

Bundles all modules into a single native Oak source file with a runtime preamble and module system. Self-contained; runs under the Oak/Magnolia interpreter.

```oak
configure({
    entry: 'main.oak'
    output: 'program.oak'
})
```

### JavaScript (Web)

Transpiles Oak to JavaScript for browser/Node.js/Deno. Escapes reserved words, handles `?`/`!` in identifiers, and adds trampoline-based tail-call elimination.

```oak
configure({
    entry: 'main.oak'
    output: 'bundle.js'
    web?: true
})
```

### WebAssembly

Compiles Oak to WebAssembly text format (experimental).

```oak
configure({
    entry: 'main.oak'
    output: 'program.wasm'
    wasm?: true
})
```

### AST (JSON)

Serializes the bundled AST as JSON for external tooling, analysis, or code generation pipelines.

```oak
configure({
    entry: 'main.oak'
    output: 'bundle.json'
    ast?: true
})
```

### Binary (Bytecode)

Compiles the bundle to a compact bytecode binary format (`.mgb`). Uses a `MGbc` header with version `2`, containing a constant pool, function table, and top-level names. Designed for the Go VM with fast startup.

```oak
configure({
    entry: 'main.oak'
    output: 'program.mgb'
    bin?: true
})
```

### Documentation (Markdown)

Generates Markdown API documentation by walking the bundled AST. Extracts module names, function signatures (including rest args), and constant declarations.

```oak
configure({
    entry: 'lib/mylib.oak'
    output: 'docs/mylib.md'
    doc?: true
})
```

### TypeScript

Wraps JavaScript output with TypeScript type stubs (`OakVal`, `OakFn`, `OakList`, `OakObject`), prefixed with `@ts-nocheck`. Useful for TypeScript interop.

```oak
configure({
    entry: 'main.oak'
    output: 'bundle.ts'
    ts?: true
})
```

### Lua 5.4

Full AST-to-Lua 5.4 transpiler. Includes a Lua runtime preamble (`__oak_eq`, `__oak_push`, `__oak_acc`, `__oak_modularize`, etc.), reserved word escaping, and `if`-expression-to-IIFE translation.

```oak
configure({
    entry: 'main.oak'
    output: 'bundle.lua'
    lua?: true
})
```

### Java 17+

Full AST-to-Java transpiler. Generates a `public class OakBundle` with a `main()` entry point, HashMap-based module system, and `Function<Object[], Object>` lambdas for closures.

```oak
configure({
    entry: 'main.oak'
    output: 'OakBundle.java'
    java?: true
})
```

### Go, C, native and graph

> **Native machine-code target is experimental:** `--native` is not yet a
> general Oak compiler or a reliable Windows EXE workflow. For example, a
> simple `print('hello')` probe on Linux did not preserve its output, and the
> output may require execute permissions. Use [`pack`](pack.md) for the tested
> interpreter-based standalone path; it is not native compilation.


```oak
configure({ entry: 'main.oak', output: 'main.go', go?: true })      // Go source
configure({ entry: 'main.oak', output: 'main.c', c?: true })        // C11 source
configure({ entry: 'main.oak', output: 'main.c', cc?: true })       // C11 + gcc -O3 -> ./main
configure({ entry: 'main.oak', output: 'main', native?: true })     // native executable
configure({ entry: 'main.oak', output: 'deps.mmd', graph?: true })  // Mermaid import graph
```

Exactly one target flag may be set per build.

## Command line

`magnolia build` maps flags one-to-one onto the config above; `magnolia build help`
prints the full reference.

```sh
magnolia build --entry src/main.oak --output dist/bundle.oak     # Magnolia bundle
magnolia build --web --entry src/app.oak --output dist/app.js    # or: build --web src/app.oak -o dist/app.js
magnolia build src/main.oak -o dist/main.c --c --no-optimize
# Export the entry module as the default export of an ES module:
magnolia build --web --esm --entry src/app.oak --output dist/app.mjs
```

| Flag | Config |
| --- | --- |
| `--entry FILE` or first positional argument | `entry` |
| `--output FILE`, `-o FILE` | `output` |
| `--web` `--ts` `--wasm` `--bin` `--ast` `--doc` `--graph` `--lua` `--java` `--go` `--c` `--cc` `--native` | the matching `<target>?` |
| `--esm` (with `--web`) | `esm?: true` |
| `--include a,b` | `includes` |
| `--includeVFS PATH` (also `--include-vfs`) | `includeVFS` |
| `--no-optimize` | `optimize?: false` |
| `--no-transpile` | `transpile?: false` |
| `--transpile-verbose` | `transpileVerbose?: true` |

The JVM/applet subcommands (`inspect`, `coverage`, `build`, `run`, `transpile`,
`restore`, `recompile`) only run when named explicitly as the first argument,
for example `magnolia build inspect --entry Counter.html --check`; an ordinary
build never loads the applet tooling or prints its text.

## Include Patterns

### Include Specific Modules

```oak
configure({
    entry: 'main.oak'
    output: 'app.js'
    includes: ['lib/math.oak', 'lib/utils.oak']
})
```

### Include with Aliases

```oak
configure({
    entry: 'main.oak'
    output: 'app.js'
    includes: [
        { name: 'utils', path: 'lib/utilities.oak' }
        { name: 'helpers', path: 'lib/help.oak' }
    ]
})
```

### Include Virtual Filesystem

Embed files accessible via `Virtual` library:

```oak
configure({
    entry: 'main.oak'
    output: 'app.js'
    includeVFS: 'assets/'
})
```

## Usage Examples

### Simple Build

```oak
{ configure: configure, compile: compile } := import('build')

configure({
    entry: 'src/app.oak'
    output: 'dist/app.js'
    web?: true
})

compile()
println('Build complete!')
```

### Build with Dependencies

```oak
{ configure: configure, compile: compile } := import('build')

configure({
    entry: 'main.oak'
    output: 'bundle.js'
    web?: true
    includes: 'lib/http.oak,lib/json.oak'
})

compile()
```

### Build Script with Logging

```oak
{ configure: configure, compile: compile } := import('build')
{ printf: printf } := import('fmt')

configure({
    entry: 'src/main.oak'
    output: 'dist/app.js'
    web?: true
    log: fn(msg) {
        printf('[BUILD] {{0}}', msg)
    }
    abort: fn(msg) {
        printf('[ERROR] {{0}}', msg)
        exit(1)
    }
})

printf('Starting build...')
compile()
printf('Build successful!')
```

## Build Process

1. **Configure** — apply config, validate mutually exclusive target flags
2. **Resolve** imports from includes and entry point (probes `.oak`/`.ok`/`.mag`/`.mg`)
3. **Compile** modules in parallel (`pmap`) — parse → transform → transpile → analyze → wrap
4. **Bundle** compiled modules into single AST tree
5. **Render** bundle for the selected target (Oak/JS/Wasm/AST/Bin/Doc/TS/Lua/Java)
6. **Write** output file

## Virtual Filesystem

Files included via `includeVFS` become accessible through the `Virtual` library:

```oak
// Build config
configure({
    includeVFS: 'templates/'  // Includes templates/*.html
})

// Runtime access
Virtual := import('Virtual')
template := Virtual.readFile('templates/index.html')
```

## Implementation Notes

- Uses `syntax` library for parsing
- Applies AST transformations via `ast-transform`
- Bundles modules via `bundle-ast`
- Transpiles via `transpile` middleware
- Resolves file paths relative to entry point

## CLI Usage

```
oak build --entry [src] --output [dest] [options]
```

**Target flags** (mutually exclusive, default is Oak):

| Flag | Output | Description |
|------|--------|-------------|
| _(none)_ | `.oak` | Bundled native Oak source |
| `--web` | `.js` | JavaScript (browsers, Node.js, Deno) |
| `--wasm` | `.wasm` | WebAssembly text format (experimental) |
| `--ast` | `.json` | Bundled AST as JSON |
| `--bin` | `.mgb` | Compact bytecode binary (Go VM) |
| `--doc` | `.md` | Markdown API documentation |
| `--ts` | `.ts` | TypeScript with type stubs |
| `--lua` | `.lua` | Lua 5.4 |
| `--java` | `.java` | Java 17+ |

`--esm` modifies `--web`: the entry module is the JavaScript default export,
rather than being automatically installed as a global. Entry code can still
perform its own side effects. It cannot be combined with `--includeVFS` and
the output should be served as a JavaScript module (normally `.mjs`). Exported
values retain their generated Oak representations; host-friendly wrappers may
provide a conventional JavaScript API.

**Options:**
- `--entry` — Entrypoint for the bundle
- `--output` / `-o` — Output file path
- `--include` — Comma-separated list of modules to include explicitly

## Limitations

- No incremental compilation (rebuilds all files)
- Limited error reporting (line/column info may be approximate)
- WebAssembly target is experimental
- No source maps generated
- Tree shaking requires explicit imports

## Parallel Module Compilation

The build pipeline now uses `pmap` from the `thread` library to compile modules in parallel. Module keys are sorted and then each module is parsed, transformed, transpiled, analyzed, and wrapped concurrently, improving build times on multi-core systems.

## See Also

- [pack.md](pack.md) - Create standalone executables
- [transpile.md](transpile.md) - AST transformation middleware
- [bundle-ast.md](bundle-ast.md) - Module bundling
- [virtual-fs.md](virtual-fs.md) - Virtual filesystem documentation
