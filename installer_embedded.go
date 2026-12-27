package main

import (
	"embed"
	"fmt"
	"os"
	"strings"
)

// The clean runtime can run its own setup interface. No second installer image
// or host filesystem source is needed by the web launcher.
//
//go:embed installer/main.oak LICENSE OAK-LICENSE internal/readline/LICENSE internal/readline/LICENSE-Go internal/readline/unix/LICENSE internal/websocket/LICENSE internal/websocket/LICENSE-Go
var installerFiles embed.FS

var installerLicenseFiles = []string{"LICENSE", "OAK-LICENSE", "internal/readline/LICENSE", "internal/readline/LICENSE-Go", "internal/readline/unix/LICENSE", "internal/websocket/LICENSE", "internal/websocket/LICENSE-Go"}

func runEmbeddedInstaller() {
	source, err := installerFiles.ReadFile("installer/main.oak")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var notices strings.Builder
	for _, name := range installerLicenseFiles {
		content, e := installerFiles.ReadFile(name)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		fmt.Fprintf(&notices, "===== %s =====\n\n%s\n\n", name, content)
	}
	files := map[string][]byte{
		packedSourceEntry:               []byte("installer/main.oak"),
		"installer/main.oak":            source,
		"payload/magnolia-licenses.txt": []byte(notices.String()),
	}
	ctx := NewContextWithCwd()
	defer ctx.Wait()
	ctx.LoadBuiltins()
	ctx.scope.put("__Oak_VFS", packedVFSValue(files))
	_, err = runPackedSourceEntry(&ctx, files)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
