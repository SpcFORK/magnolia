package main

import (
	"encoding/json"
	"testing"
)

func TestUILayoutEmbedded(t *testing.T) {
	layout, err := bootstrapUILayout()
	if err != nil {
		t.Fatal(err)
	}
	if len(layout.Nodes) != 3 || layout.Nodes[0].Draw.Text != "Downloading Magnolia" || layout.Nodes[1].Role != "percentage" || layout.Nodes[2].Role != "progress" {
		t.Fatalf("unexpected retained UI: %+v", layout)
	}
}

func TestUILayoutRejectsUnsupportedContent(t *testing.T) {
	cases := []struct {
		name   string
		modify func(*uiLayout)
	}{
		{"version", func(v *uiLayout) { v.Version++ }},
		{"surface", func(v *uiLayout) { v.Surface = "" }},
		{"roles", func(v *uiLayout) { v.Nodes[0].Role = "unexpected" }},
		{"unknown operation", func(v *uiLayout) { v.Nodes[0].Draw.Op = 999 }},
		{"font", func(v *uiLayout) { v.Nodes[0].Draw.FontSize = 0 }},
		{"transparent", func(v *uiLayout) { v.Nodes[1].Draw.Color = 1 }},
		{"progress bounds", func(v *uiLayout) { v.Nodes[2].Draw.W = 9999 }},
		{"progress radius", func(v *uiLayout) { v.Nodes[2].Draw.Radius = 2 }},
		{"verifying label", func(v *uiLayout) { v.VerifyingText = "" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var layout uiLayout
			if err := json.Unmarshal(embeddedUILayout, &layout); err != nil {
				t.Fatal(err)
			}
			tc.modify(&layout)
			data, err := json.Marshal(layout)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := parseUILayout(data); err == nil {
				t.Fatal("invalid retained UI accepted")
			}
		})
	}
	if _, err := parseUILayout([]byte("{")); err == nil {
		t.Fatal("malformed JSON accepted")
	}
}
