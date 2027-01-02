package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"

	"github.com/spcfork/magnolia/internal/stdlib"
)

// The standard library registry is the FILESYSTEM, not this file: lib/*.oak
// (recursively, including lib/async/...) is embedded wholesale and the
// stdlibs map is derived at init by walking it. Adding a library means
// adding a file under lib/ -- no Go edits. (Semi-bootstrap: registry
// ownership moved out of Go; embed.FS read happens once at init.)
//
//go:embed lib
var libFS embed.FS

// stdlibSource returns the embedded source of lib/<name>.oak, resolving
// compat aliases first. Direct per-file read: an import costs one file
// access (~30us), never a tree walk.
func stdlibSource(name string) (string, bool) {
	if target, ok := stdlibAliases[name]; ok {
		name = target
	}
	data, err := libFS.ReadFile("lib/" + name + ".oak")
	if err != nil {
		return "", false
	}
	return string(data), true
}

// stdlibExists reports whether an embedded standard library exists.
func stdlibExists(name string) bool {
	_, ok := stdlibSource(name)
	return ok
}

// allStdlibSources walks the whole embedded tree (used only by the
// ___stdlibs introspection builtin). Results are cached.
var (
	allStdlibsOnce sync.Once
	allStdlibs     map[string]string
)

func allStdlibSources() map[string]string {
	allStdlibsOnce.Do(func() {
		allStdlibs = make(map[string]string)
		fsErr := fs.WalkDir(libFS, "lib", func(path string, d fs.DirEntry, werr error) error {
			if werr != nil || d.IsDir() || !strings.HasSuffix(path, ".oak") {
				return werr
			}
			data, rerr := libFS.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			allStdlibs[strings.TrimPrefix(strings.TrimSuffix(path, ".oak"), "lib/")] = string(data)
			return nil
		})
		if fsErr != nil {
			panic(fmt.Sprintf("stdlib registry: walking embedded lib/: %v", fsErr))
		}
		for alias, target := range stdlibAliases {
			if data, ok := allStdlibs[target]; ok {
				allStdlibs[alias] = data
			}
		}
	})
	return allStdlibs
}

// Compat aliases: import names that predate renames/case changes. The
// filesystem remains the source of truth; these resolve to the same
// embedded bytes under their historical names.
var stdlibAliases = map[string]string{
	"bmp":             "image-bmp",
	"ico":             "image-ico",
	"ppm":             "image-ppm",
	"tga":             "image-tga",
	"qoi":             "image-qoi",
	"gui":             "GUI",
	"linux":           "Linux",
	"async/event-bus": "async-event-bus",
}

func isStdLib(name string) bool {
	// snapshot libs count as stdlib for import dispatch: a selfupdated
	// binary may carry libs that never existed in this build's go:embed
	// set (new modules, renamed modules) — without this check the import
	// resolver errors with 'Could not open' before LoadLib ever runs.
	return stdlibExists(name) || snapshotHasLib(name)
}

func (c *Context) LoadLib(name string) (Value, *runtimeError) {
	// self-snapshot first: a binary carrying an update trailer serves its
	// patched libs without any Go toolchain. The snapshot source has been
	// parse-gated by tools/selfupdate.oak at write time.
	programBytes, fromSnapshot := snapshotLibSource(name)
	program := ""
	if fromSnapshot {
		program = string(programBytes)
	} else {
		var ok bool
		program, ok = stdlibSource(name)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("%s is not a valid standard library; could not import", name),
			}
		}
	}

	c.eng.importLock.RLock()
	imported, ok := c.eng.importMap[name]
	c.eng.importLock.RUnlock()
	if ok {
		return ObjectValue(imported.vars), nil
	}

	ctx := c.ChildContext(c.rootPath)
	ctx.currentFile = "(lib:" + name + ")"
	ctx.LoadBuiltins()

	ctx.Unlock()
	_, err := ctx.evalGo(strings.NewReader(program))
	ctx.Lock()
	if err != nil {
		if runtimeErr, ok := err.(*runtimeError); ok {
			return nil, runtimeErr
		} else {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Error loading %s: %s", name, err.Error()),
			}
		}
	}

	c.eng.importLock.Lock()
	c.eng.importMap[name] = ctx.scope
	c.eng.importLock.Unlock()
	return ObjectValue(ctx.scope.vars), nil
}

func (c *Context) loadAllLibs() error {
	for _, libname := range stdlib.AutoLoadOrder {
		_, err := c.Eval(strings.NewReader(fmt.Sprintf("import('%s')", libname)))
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *Context) mustLoadAllLibs() {
	if err := c.loadAllLibs(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
