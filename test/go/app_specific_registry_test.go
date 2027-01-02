package main

import (
	"os"
	"strings"
	"testing"

	"github.com/spcfork/magnolia/internal/stdlib"
)

// Application-specific media implementations must not be auto-loaded as VM
// stdlibs. They may be available on demand (importable by name) but must not
// be in the auto-load list. Genuine JVM and AWT services remain independently
// available to class files.
func TestMediaSpecificImplementationsNotRegistered(t *testing.T) {
	autoLoad := map[string]bool{}
	for _, name := range stdlib.AutoLoadOrder {
		autoLoad[name] = true
	}
	for _, name := range []string{
		"swf-as3-cws", "swf-as3-abc-pool", "swf-as3-abc-signatures",
		"swf-as3-abc-structure", "swf-tag-scan", "swf-audio-timeline",
		"swf-audio", "swf-stream-mp3", "runtime-js-mp3", "fliplay-control",
		"avm1-preloader", "avm1-swf-timeline-prefix",
		"avm1-swf-button-prefix", "avm1-root-timeline",
	} {
		if autoLoad[name] {
			t.Errorf("application-specific media module auto-loaded in core: %s", name)
		}
	}
	runtime, err := os.ReadFile("lib/applet-runtime.oak")
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range []string{
		"fliplay.loaded:Z", "fliplay.frame_number:I", "fliplay.display_frame:Z",
		"fliplay.bimage:Ljava/awt/Image;", "com/macromedia/flash/",
	} {
		if strings.Contains(string(runtime), member) {
			t.Errorf("JVM runtime contains application-specific dependency: %s", member)
		}
	}
	for _, file := range []string{"internal/runtime/env.go", "lib/build-analyze.oak", "lib/build-render.oak"} {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(source), "___swf_mp3_decode") {
			t.Errorf("Flash-specific codec still wired into core: %s", file)
		}
	}
}
