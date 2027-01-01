package main

import (
	"testing"
	"time"
)

// This is an owned synthetic action sequence. It checks that button-only
// _root.play is opt-in and does not add it to the old preloader host.
func TestEmbeddedAVM1ButtonPlayIsOptIn(t *testing.T) {
	cli := buildFixtureCLI(t)
	source := `std := import('std')
vm := import('avm1-preloader')
// Push int 0, Push string _root, GetVariable, Push string play,
// CallMethod, Pop, End. No original media bytes are loaded.
code := [150,12,0,7,0,0,0,0,0,95,114,111,111,116,0,
         28,150,6,0,0,112,108,97,121,0,82,23,0] |>
        std.reduce('', fn(acc, v) acc + char(v))
old := vm.run(code, 1, 1)
button := vm.runButton(code)
valid := old.type = :error & button.type = :ok & button.stackDepth = 0 &
         len(button.events) = 1 & button.events.(0).target = '_root' &
         button.events.(0).name = 'play'
print(string(valid) + '\n')`
	if got := runFixtureCLI(t, cli, source, false, 30*time.Second); got != "true\n" {
		t.Fatalf("button/preloader capability separation did not hold: %q", got)
	}
}
