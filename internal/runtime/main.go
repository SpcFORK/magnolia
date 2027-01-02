package runtime

import (
	"io/fs"
	"os"
	"strings"

	"github.com/spcfork/magnolia/internal/allocprof"
	"github.com/spcfork/magnolia/internal/wasmcli"
)

func cutArg(index int) {
	os.Args = append(os.Args[:index], os.Args[index+1:]...)
}

// ConfigureAssets supplies the embedded distribution assets used by the runtime.
// Call once before evaluating programs or starting the CLI.
func ConfigureAssets(assets fs.FS) {
	libFS = assets
	cmdFS = assets
	installerFiles = assets
	cliCommands = buildCliCommands()
}

// Main runs the Magnolia command-line interface using the supplied distribution assets.
func Main(assets fs.FS) {
	ConfigureAssets(assets)
	runTestProbe()
	defer allocprof.AtExit()

	if runPackFile() {
		return
	}

	// --no-hints (anywhere in argv): skip the pre-run hints pass.
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--no-hints" {
			runHintsEnabled = false
			os.Args = append(os.Args[:i], os.Args[i+1:]...)
			break
		}
	}

	if len(os.Args) > 1 {
		if os.Args[1] == "--installer" {
			cutArg(1)
			runEmbeddedInstaller()
			return
		}
		arg := os.Args[1]
		argsLen := len(os.Args)
		if arg == "--repl-html" {
			addr := "0.0.0.0:8099"
			if argsLen > 2 && strings.Contains(os.Args[2], ":") {
				addr = os.Args[2]
			}
			os.Exit(runReplHTML(addr))
		}

		if arg == "wasm" {
			os.Exit(wasmcli.Run(os.Args[2:], os.Stdout, os.Stderr))
		}

		if argsLen > 2 {
			switch arg {
			case "--normal", "-n":
				cutArg(1)
				runFile(os.Args[1])
				return
			case "--bytecode", "-b":
				cutArg(1)
				// TODO-28a (§19.3): --trace-dispatch enables the per-opcode
				// dispatch counter (dumped to stderr at VM exit) so the
				// superinstruction work is spent on measured hotspots.
				for i := 1; i < len(os.Args); i++ {
					if os.Args[i] == "--trace-dispatch" {
						traceDispatchEnabled = true
						os.Args = append(os.Args[:i], os.Args[i+1:]...)
						break
					}
				}
				runFileBytecode(os.Args[1])
				return
			case "--executable", "-x":
				cutArg(1)
				runFileBinary(os.Args[1])
				return
			}
		}

		if isCommand := performCommandIfExists(arg); !isCommand {
			switch {
			case strings.HasSuffix(arg, ".wasm"):
				os.Exit(wasmcli.Run(os.Args[1:], os.Stdout, os.Stderr))
			case strings.HasSuffix(arg, ".mb"), strings.HasSuffix(arg, ".mgb"), strings.HasSuffix(arg, ".magb"):
				runFileBinary(arg)
			default:
				runFile(arg)
			}
		}
		return
	}

	if isStdinReadable() {
		runStdin()
		return
	}

	runRepl()
}
