# Pack Library (pack)

## Overview

`libpack` packages Oak programs as standalone, self-contained executables by bundling source code, dependencies, and resources into a single binary.

## Import

```oak
pack := import('pack')
{ pack: pack, configure: configure } := import('pack')
```

## Features

- **Standalone binaries**: Creates executable files with embedded Oak runtime
- **Dependency bundling**: Automatically includes all imported modules
- **Virtual filesystem**: Embeds resources accessible at runtime
- **Cross-platform packaging**: Uses an explicitly supplied target-platform Magnolia interpreter via `--interp`
- **Self-contained application**: Includes the interpreter, bundled static imports, and explicitly requested VFS files; OS libraries and dynamically loaded files may still be required
- **Custom interpreter embedding**: Choose which Oak interpreter binary to bundle

## Functions

### `configure(config)`

Configures the pack system.

**Parameters (config object):**
- `entry` - Entry point file (required)
- `output` - Output executable path (required)
- `includes` - Additional modules to bundle
- `includeVFS` - Files/directories for virtual filesystem. Supports `target:source` mapping syntax (e.g., `views:templates/`), comma-separated values, and recursive directory walking
- `interp` - Path to the Oak interpreter binary to embed in the packed output. Defaults to the currently running interpreter. Use this to package for a different platform or OS by pointing to a compatible interpreter binary
- `oakExe` - Path to the Oak executable used to run the build subprocess. Defaults to the current process executable
- `web?` - Experimental: web target for pack (boolean)
- `wasm?` - Experimental: wasm target for pack (boolean)
- `log` - Logging function
- `abort` - Error handler; the default logs and exits. If a custom handler returns, `run` returns `{type: :error, message}`
- `exec` - Custom exec function (default: `exec` builtin)

```oak
{ configure: configure } := import('pack')

configure({
    entry: 'src/main.oak'
    output: 'myapp'
    includeVFS: 'assets/'
})
```

### `pack()`

Executes the packing process. `run(config)` and a configured `pack()` return
`{type: :ok, output}` on success. A custom returning abort handler receives a
diagnostic and `run` returns `{type: :error, message}` on failure.

```oak
{ configure: configure, pack: pack } := import('pack')

configure({
    entry: 'app.oak'
    output: 'dist/myapp'
})

pack()
println('Executable created!')
```

## Virtual Filesystem Patterns

### Include Single Directory

```oak
configure({
    entry: 'main.oak'
    output: 'app'
    includeVFS: 'templates/'
})

// Runtime access:
// ___packed_vfs().readFile('templates/index.html')
```

### Include Multiple Directories

```oak
configure({
    entry: 'main.oak'
    output: 'app'
    includeVFS: [
        'templates/'
        'static/css/'
        'static/js/'
    ]
})
```

### Include with Custom Paths

```oak
configure({
    entry: 'main.oak'
    output: 'app'
    includeVFS: [
        'views:templates/'       // templates/ → views/
        'assets:static/'         // static/ → assets/
    ]
})

// Runtime: ___packed_vfs().readFile('views/index.html')
```

## Usage Examples

### Simple Executable

```oak
{ configure: configure, pack: pack } := import('pack')

configure({
    entry: 'hello.oak'
    output: 'hello'
})

pack()
```

### Web Server with Assets

```oak
{ configure: configure, pack: pack } := import('pack')

configure({
    entry: 'server.oak'
    output: 'webserver'
    includes: ['lib/http.oak', 'lib/router.oak']
    includeVFS: [
        'static/css/'
        'static/js/'
        'templates/'
    ]
})

pack()
println('Packaged web server created!')
```

### CLI Tool with Config

```oak
{ configure: configure, pack: pack } := import('pack')
{ printf: printf } := import('fmt')

configure({
    entry: 'src/cli.oak'
    output: 'bin/mytool'
    includeVFS: 'config/'
    log: fn(msg) {
        printf('[PACK] {{0}}', msg)
    }
})

pack()
```

### Cross-Platform Build Script

Use `--interp` to point to a different-platform Magnolia interpreter for cross-platform packaging:

```oak
{ configure: configure, pack: pack } := import('pack')
{ printf: printf } := import('fmt')

platforms := [
    { name: 'linux-x64', output: 'dist/app-linux', interp: 'bin/oak-linux-amd64' }
    { name: 'windows-x64', output: 'dist/app-windows.exe', interp: 'bin/oak-windows-amd64.exe' }
    { name: 'darwin-x64', output: 'dist/app-macos', interp: 'bin/oak-darwin-amd64' }
]

each(platforms, fn(platform) {
    printf('Building for {{0}}...', platform.name)
    
    configure({
        entry: 'src/main.oak'
        output: platform.output
        interp: platform.interp
        includeVFS: 'resources/'
    })
    
    pack()
    printf('✓ {{0}} complete', platform.name)
})
```

## Accessing Embedded Resources

Files included via `includeVFS` are accessible through the packed VFS:

```oak
// At build time
configure({
    includeVFS: 'templates/'
})

// At runtime in main.oak
template := ___packed_vfs().readFile('templates/index.html')
if template != ? -> {
    println('Template loaded: ' + string(len(template)) + ' bytes')
}
```

## Pack Workflow

1. **Parse** entry point
2. **Resolve** dependencies (imports)
3. **Collect** VFS files from `includeVFS`
4. **Bundle** all Oak code into single AST
5. **Embed** runtime + code + VFS data
6. **Generate** executable binary
7. **Write** output file with execute permissions

## CLI: Windows and Linux executables

`pack` appends bundled Oak source to a Magnolia interpreter; it does **not**
compile Oak to machine code. The interpreter determines the output platform.
On Linux, create a standalone host executable with:

```sh
magnolia pack --entry app.oak --output app --includeVFS assets:assets/
./app
```

To produce a Windows x64 PE executable from a Magnolia source checkout, first
cross-build a Windows interpreter, then supply it to the host packer:

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o /tmp/magnolia-windows.exe .
magnolia pack --entry app.oak --output app.exe \
  --interp /tmp/magnolia-windows.exe --includeVFS assets:assets/
```

The `.exe` extension alone does not change the target. The `--interp` file
must be a compatible Magnolia interpreter built for the intended OS and
architecture; the packer does not compile it or verify compatibility. Test the
result on the target system. A native Windows host may omit `--interp` to use
its running interpreter. Cross-packaging tests verify the PE header and payload,
but do not execute Windows programs on a non-Windows host.

The packer builds in a unique staging directory beside the destination and
installs only after a successful build and write. It rejects an output matching
the entry source or interpreter, fails on missing requested VFS inputs, and
reports build diagnostics. The destination directory must already exist and
be writable. The native VFS reader limits the serialized payload to 64 MiB,
4,096 files, and 4,096 bytes per filename; `__oak_entry__` is reserved. VFS
resources can be read by `___packed_vfs().readFile('assets/name')`. Native
packed VFS access is read-only; dynamic imports and files outside the bundle
still require explicit inclusion or a host filesystem. Interrupted processes
can leave a staging directory behind.

For the separate experimental machine-code route and its limitations, see
[build targets](build.md#go-c-native-and-graph).

## Platform-Specific Outputs

### Linux/macOS

```oak
configure({
    entry: 'app.oak'
    output: 'myapp'  // Creates executable 'myapp'
})
```

### Windows

```oak
configure({
    entry: 'app.oak'
    output: 'myapp.exe'  // Creates 'myapp.exe'
})
```

## Binary Format

The packed binary consists of the Oak interpreter with appended data segments:

1. **Oak bundle** — The bundled Oak source code, followed by its byte-length and the magic bytes `oak \x19\x98\x10\x15`
2. **VFS data** — Serialized virtual filesystem contents, followed by its byte-length and magic bytes `vfs \x01\x00\x00\x00`

At runtime, the interpreter detects these appended segments and loads the bundle and VFS automatically.

## CLI Usage

```
oak pack --entry [src] --output [dest] [options]
```

**Options:**
- `--entry` — Entrypoint for the bundle
- `--output` / `-o` — Output binary path
- `--include` — Comma-separated list of modules to include explicitly
- `--interp` — Path to the Magnolia interpreter to embed (default: current process)
- `--includeVFS` — File/directory or `target:source` mapping to embed

## Build vs Pack

**`build`**: Compiles to JavaScript/WebAssembly/Oak source
**`pack`**: Creates a standalone executable containing the interpreter and Oak bundle

```oak
// build - outputs JavaScript
build.configure({ entry: 'app.oak', output: 'app.js', web?: true })
build.compile()

// pack - outputs executable binary
pack.configure({ entry: 'app.oak', output: 'app' })
pack.pack()
```

## Implementation Notes

- Uses `build` library internally for bundling
- Embeds Oak runtime into output binary
- Sets executable permissions on Unix platforms
- Recursively processes directories in `includeVFS`
- Preserves directory structure in virtual filesystem
- Uses `pack-utils` for platform-specific operations

## Limitations

- Output file size includes runtime + all dependencies
- No compression of embedded resources
- Cannot update VFS files after packing
- Limited to including text files (binary files may have issues)
- No code signing or notarization
- No custom runtime flags

## Use Cases

- **CLI tools**: Self-contained command-line utilities
- **Web servers**: Embed templates and static assets
- **Scripts**: Distribute Oak scripts as executables
- **Games**: Bundle assets with game logic
- **Installers**: Create setup programs

## Performance Considerations

- Pack time scales with number of files in VFS
- Runtime VFS access is in-memory (fast)
- Larger VFS increases binary size
- First load extracts VFS to memory

## See Also

- [build.md](build.md) - Oak compiler and bundler
- [virtual-fs.md](virtual-fs.md) - Virtual filesystem documentation
- [pack-utils.md](pack-utils.md) - Pack utility functions
- `___packed_vfs()` - Runtime packed VFS access
