package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPackStagingTempDir(t *testing.T) {
	ctx := NewContextWithCwd()
	defer ctx.Wait()
	parent := t.TempDir()
	v, err := ctx.rtTempDir([]Value{MakeString(parent)})
	if err != nil {
		t.Fatal(err)
	}
	dir, ok := v.(*StringValue)
	if !ok {
		t.Fatalf("expected staging directory, got %v", v)
	}
	name := dir.stringContent()
	if filepath.Dir(name) != parent || !strings.HasPrefix(filepath.Base(name), ".magnolia-pack-") {
		t.Fatalf("unexpected staging directory %q", name)
	}
	if info, statErr := os.Stat(name); statErr != nil || !info.IsDir() {
		t.Fatalf("missing staging directory: %v", statErr)
	}
	v2, err := ctx.rtTempDir([]Value{MakeString(parent)})
	if err != nil || v2.(*StringValue).stringContent() == name {
		t.Fatalf("staging directories were not unique: %v, %v", v2, err)
	}
	v, err = ctx.rtTempDir([]Value{MakeString(filepath.Join(parent, "missing"))})
	if err != nil || v != null {
		t.Fatalf("missing parent must fail: %v, %v", v, err)
	}
	if _, err := ctx.rtTempDir([]Value{IntValue(1)}); err == nil {
		t.Fatal("non-string path must fail")
	}
}
