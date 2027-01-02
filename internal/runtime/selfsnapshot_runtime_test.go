package runtime

import (
	"strings"
	"testing"
)

func TestSnapshotRuntimeLibrarySources(t *testing.T) {
	ctx := NewContext(t.TempDir())
	ctx.eng.snapshotFiles = map[string][]byte{
		"lib/GUI.oak":              []byte("snapshot canonical GUI"),
		"GUI.oak":                  []byte("lower-priority GUI"),
		"lib/snapshot-only.oak":    []byte("snapshot-only source"),
		"async/extra-snapshot.oak": []byte("nested snapshot source"),
		"lib/gui-color.oak":        {}, // Empty entries fall back to embedded source.
	}

	get := func(name string) (string, bool) {
		t.Helper()
		v, err := ctx.rtLib([]Value{MakeString(name)})
		if err != nil {
			t.Fatal(err)
		}
		if s, ok := v.(*StringValue); ok {
			return s.stringContent(), true
		}
		if v != null {
			t.Fatalf("%s: unexpected source %v", name, v)
		}
		return "", false
	}
	for _, name := range []string{"GUI", "gui"} {
		if source, ok := get(name); !ok || source != "snapshot canonical GUI" {
			t.Fatalf("%s source = %q, %v", name, source, ok)
		}
	}
	for name, want := range map[string]string{"snapshot-only": "snapshot-only source", "async/extra-snapshot": "nested snapshot source"} {
		if source, ok := get(name); !ok || source != want {
			t.Fatalf("%s source = %q, %v", name, source, ok)
		}
		exists, err := ctx.rtIsLib([]Value{MakeString(name)})
		if err != nil || exists != BoolValue(true) {
			t.Fatalf("%s exists = %v, %v", name, exists, err)
		}
	}
	if source, ok := get("gui-color"); !ok || !strings.Contains(source, "fn rgb(") {
		t.Fatalf("empty snapshot did not fall back to embedded source: %q", source)
	}
	if _, ok := get("definitely-not-snapshot-lib"); ok {
		t.Fatal("unknown library was found")
	}
	exists, err := ctx.rtIsLib([]Value{MakeString("definitely-not-snapshot-lib")})
	if err != nil || exists != BoolValue(false) {
		t.Fatalf("unknown library exists = %v, %v", exists, err)
	}

	value, err := ctx.oakStdlibs(nil)
	if err != nil {
		t.Fatal(err)
	}
	inventory := value.(ObjectValue)
	for name, want := range map[string]string{
		"GUI": "snapshot canonical GUI", "gui": "snapshot canonical GUI",
		"snapshot-only": "snapshot-only source", "async/extra-snapshot": "nested snapshot source",
	} {
		source, ok := inventory[name].(*StringValue)
		if !ok || source.stringContent() != want {
			t.Fatalf("inventory[%s] = %v, want %q", name, inventory[name], want)
		}
	}
	plain := NewContext(t.TempDir())
	plain.eng.snapshotFiles = nil
	if v, e := plain.rtIsLib([]Value{MakeString("snapshot-only")}); e != nil || v != BoolValue(false) {
		t.Fatalf("snapshot leaked between contexts: %v %v", v, e)
	}
}
