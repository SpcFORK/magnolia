# Foreign inputs through macros

`foreign` is a builtin syntactic macro. The first argument is a **literal
filetype** (or `:native` for a machine-word procedure); no `mc` declaration or
import preamble is needed. The macro checks its mode and arity and emits calls
to existing Magnolia libraries. It does not open files, load shared libraries,
compile Java, or evaluate path expressions during expansion. However, if a
`foreign` form is inside a user `mc` body, the emitted call executes when that
body runs during expansion and can read files or invoke native code. Macro
execution is not a sandbox; use only trusted macro definitions.

```oak
config := foreign(:json, 'config/settings.json')
if config.type = :ok -> print(config.value.name)

vfs := import('Virtual').createVirtualFS({ 'settings.json': '{"port":8080}' })
settings := foreign(:json, vfs, 'settings.json')
raw := foreign(:bytes, vfs, 'settings.json')
```

The two file forms are `foreign(:filetype, path)` and
`foreign(:filetype, vfs, path)`. The first uses the running environment's
filesystem: relative paths are relative to its working directory, not to the
importing source file. The second uses the supplied object’s synchronous
`readFile(path)` method, which must return a byte string or `?` for missing
files. `Virtual.createVirtualFS()` has this shape; a custom VFS works too.
The browser's default filesystem is itself a VFS, so the first form can also
read browser-VFS files; this is separate from an explicitly supplied VFS.
Path and VFS expressions run once at the call site. No file is embedded in
built artifacts: ship or populate the filesystem/VFS separately. A call reads
again each time it runs.

Filetypes and return values:

| Type | Adapter |
| --- | --- |
| `:text`, `:txt`, `:bytes`, `:bin` | Exact Oak byte string; these names are aliases, with no character-set conversion. `:bytes` can carry any filetype, including formats without a decoder here. |
| `:oak`, `:magnolia` | Parse Magnolia/Oak source into a list of syntax nodes. Parsing does not expand macros, import dependencies, or execute the file. |
| `:js`, `:javascript` | Parse the supported JavaScript subset into a `jsBlock` syntax tree, without executing the file. Unsupported or lossy constructs return an error with diagnostics; this is not a complete JavaScript parser. |
| `:json`, `:csv`, `:ini`, `:toml`, `:yaml`/`:yml`, `:xml`, `:msgpack`/`:mpk` | The corresponding existing `json`, `data-*`, or `msgpack` parser. CSV uses its default options. XML returns its existing node list. |
| `:jpeg`, `:jpg`, `:image` | Shared bounded JPEG decoder (`:jpeg`, `:jpg`) or signature-selected PNG/JPEG decoder (`:image`). JPEG is limited to baseline grayscale/JFIF; see [prototype extraction](prototype-extraction.md). |
| `:png` | Portable PNG decoder: noninterlaced indexed (1/2/4/8-bit) or 8-bit grayscale, RGB, grayscale-alpha and RGBA; at most 64 KiB and bounded dimensions. The value contains dimensions and ARGB pixels; unsupported PNG variants return an error. |

Success is `{type: :ok, value: ...}`; file and explicit-VFS failures return
`{type: :error, kind: :foreign, error: ..., message: ...}`. Errors from existing decoders and
JVM/native subsystems retain their own shapes. A literal unsupported type or
wrong number of macro arguments stops expansion. The type is explicit, not
inferred from a suffix; for arbitrary binary formats use `:bytes` and choose a
decoder yourself.

Host reads are limited to 1 MiB (including a read after the boundary to detect
larger files), regardless of the earlier `stat`. Explicit VFS return values are
checked against the same limit **after** `readFile` returns, so a custom VFS
must enforce its own allocation limits. Paths are not confined to a directory,
and symlinks, permissions, concurrent writes and path normalization follow
the underlying filesystem/VFS. This feature is not a sandbox.

For CSV header/record and per-row validation, see
[checked CSV files](csv-files.md).

### Checked file reads

Use `foreign(:checked, :filetype, path, predicate)` or
`foreign(:checked, :filetype, vfs, path, predicate)` to read and check a file
in one expression. The filetype must be one of the file formats above; native
and JVM modes are not supported by this form:

```oak
loaded := foreign(:checked, :json, 'config.json',
    fn(config) type(config) = :object & type(config.port) = :int)
```

The path (and VFS, if provided) is evaluated and the read/decode runs first;
the predicate expression is then evaluated once, even if the read failed.
A prior `:error` is returned unchanged without calling the predicate. For an
`:ok` object with a `value` field, the predicate is called once; only `true`
accepts it and returns the original result object. Rejection, a malformed
result or a non-function predicate yields a `:foreign` error. A prior error
wins even if the predicate is invalid. Predicate exceptions propagate, and its
side effects are not undone. This checks the decoded value, **not** whether
the input was parsed strictly; it does not add path confinement, resource
limits beyond those described above, or a security boundary. Image formats' value is
their decoder result object, as in the table above. For an already-obtained
result, `import('foreign-files').validate(result, predicate)` exposes the same
validation operation directly.

For language inputs, `.value` is syntax data, not the result of running the
program. For example, `foreign(:oak, vfs, 'module.oak').value` returns the
unexpanded Oak AST. Loading source does not make its definitions callable.
The `:java`/`:class` and `:native` modes described below have separate,
explicit callable interfaces and are not covered by this parse-only promise.

The existing parsers define the actual accepted subsets and error behavior;
this wrapper is **not a strict validation layer**. In particular, JSON can
accept trailing/malformed input the parser does not reject, and CSV/INI/TOML/
YAML/XML parsers can accept or skip unsupported syntax. YAML has no anchors,
aliases or tags. The byte cap is not a nesting, CPU, output-size or memory
bound for the parsers. Do not treat `:ok` as proof of standards compliance or
use these parsers as a security boundary for hostile input.

## CLI arguments and shell source

`foreign(:args)` returns `cli.parse()`; `foreign(:args, argv)` parses the
provided list with `cli.parseArgv`. These are ordinary runtime calls, not
compile-time access to the build process's arguments.

`foreign(:shell, vfs, path)` (or `:sh`) reads shell source as text without
executing it. The supplied VFS may be the filesystem used by `shell.Shell(vfs)`.
`foreign(:shell, path)` uses a packed VFS if present; otherwise it returns an
error rather than silently reading the host. Use `foreign(:shell, :host, path)`
for an explicit bounded host-file read. Reading is not shell parsing or command
execution; callers choose separately whether to pass source to `shell.exec`.
The VFS reader is an application-supplied callback and may itself have effects.

## JVM inputs

```oak
// A static method in Magnolia's small Oak-only Java subset.
f := foreign(:java, 'Math.java', 'twice', '(I)I')
if f.type = :ok -> print(string(f.call(9).value))

// The optional VFS is in the same position as for other filetypes.
g := foreign(:class, vfs, 'Math.class', 'twice', '(I)I')
```

`:java` reads one `.java` file with the Oak-only subset compiler; it never calls
`javac` or a JVM. `:class` reads one `.class` file. Both use Magnolia's existing
bounded class reader, reachable-code linker and JVM-subset interpreter, not
arbitrary Java translation or a full JVM. Supported exported method descriptors
are restricted to zero through sixteen `int` parameters and either `int` or
`void` return, for example `()I`, `(II)I` or `(II)V`; the selected method
must be static. Every argument is checked as a signed 32-bit integer. The
Oak-only source subset can declare these signatures and call same-class
`int`-returning methods with zero to sixteen integer arguments. It is not a
general Java compiler. A successful import returns an object
with `call(args...)`; calls return the existing VM result, including `.value`
and possible output/errors. Each call creates a fresh VM state with the
existing 100,000-step, 64-depth and 65,536-array-cell defaults. The existing VM
may run initialization/constructors; do not regard those limits as isolation
from all resource or host effects. Only one class is supplied; missing helper
classes or unsupported reachable code are errors. JARs, multi-file Java and
arbitrary Java APIs are not supported by these macro forms. See
[the applet/JVM documentation](applet.md) for the broader Builder workflow. For
explicit in-memory sources, `import('foreign-java').loadSource('Math.java',
source, 'twice', '(I)I')` uses the same checked single-class adapter and call
budgets without filesystem access.

`java-int-args` in `test/main.oak` exercises forward calls, `(II)I`, `(III)I`, `(II)V`,
16 arguments, class bytes, overflow and invalid inputs on native, bytecode,
JS and generated Go. The registered `java-int-oracle` suite checks 40
deterministic signed-int triples against precomputed Python wraparound values. This is not a reference-JDK
comparison or proof of general Java semantics; no JDK was available locally.

## Native machine-word procedure

```oak
proc := foreign(:native, 'libc.so.6', 'getpid') // Linux example only
if proc.type = :ok -> print(string(proc.call().r1))
```

This uses `sys.resolve` and `sys.call`, **not** a typed FFI. Resolution happens
at runtime and may execute shared-library initialization. The returned
`call(args...)` passes at most 12 arguments to the existing machine-word ABI;
the actual backend may have a lower limit. The caller must supply the exact
platform library name, calling convention, argument/result types, pointer
lifetimes and thread constraints. Wrong declarations or memory can corrupt the
process or crash it. There is no ABI validation, automatic string termination,
float/struct ABI support, unloading or sandboxing. Linux native interpretation
needs cgo; Windows has its platform implementation; unsupported platforms and
JS/Node generally report errors, while generated Go currently has stubbed FFI.
Generated C FFI support is platform/build dependent. Never pass untrusted native
libraries or pointers. See [sys](sys.md).

`foreign` is reserved for bare calls in the same way as `comprehend`; property
calls are ordinary. An explicit `mc foreign(...)` or API macro overrides the
builtin in its context. Existing macro preprocessing, hygiene and backend
limitations remain in [syntax macros](syntax-macros.md).
