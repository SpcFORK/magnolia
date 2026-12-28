package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// The UI is compiled from installer-web-ui.oak via ui-sdk/ui-core. Embedding
// the DrawList keeps the bootstrapper independent of the downloaded runtime.
//
//go:embed installer-ui.json
var embeddedUILayout []byte

type uiDrawOp struct {
	Op         int    `json:"op"`
	X          int32  `json:"x"`
	Y          int32  `json:"y"`
	W          int32  `json:"w"`
	H          int32  `json:"h"`
	Radius     int32  `json:"radius"`
	Color      uint32 `json:"color"`
	FontSize   int32  `json:"fontSize"`
	FontWeight int32  `json:"fontWeight"`
	Text       string `json:"text"`
}
type uiLayoutNode struct {
	Role string   `json:"role"`
	Draw uiDrawOp `json:"draw"`
}
type uiLayout struct {
	Version       int            `json:"version"`
	Surface       string         `json:"surface"`
	Width         int32          `json:"width"`
	Height        int32          `json:"height"`
	BarColor      uint32         `json:"barColor"`
	VerifyingText string         `json:"verifyingText"`
	Nodes         []uiLayoutNode `json:"nodes"`
}

// Only the closed subset used by this screen is accepted. An invalid or stale
// generated layout must fail before opening the progress window. Source drift
// is checked against the Oak UI generator by the installer tests.
func parseUILayout(data []byte) (*uiLayout, error) {
	var layout uiLayout
	if err := json.Unmarshal(data, &layout); err != nil {
		return nil, fmt.Errorf("invalid installer UI: %w", err)
	}
	if layout.Version != 1 || layout.Surface == "" || layout.VerifyingText == "" || layout.Width != 720 || layout.Height != 400 || len(layout.Nodes) != 3 || layout.BarColor>>24 != 255 {
		return nil, errors.New("unsupported installer UI layout")
	}
	roles := [...]string{"title", "percentage", "progress"}
	for i, node := range layout.Nodes {
		op := node.Draw
		if node.Role != roles[i] || op.X < 0 || op.Y < 0 || op.X >= layout.Width || op.Y >= layout.Height || op.Color>>24 != 255 {
			return nil, errors.New("invalid installer UI node")
		}
		if i < 2 {
			if op.Op != 2 || op.FontSize < 8 || op.FontSize > 72 || op.FontWeight < 100 || op.FontWeight > 900 || op.Text == "" {
				return nil, errors.New("invalid installer UI text")
			}
		} else if op.Op != 1 || op.Radius != 0 || op.W <= 0 || op.H <= 0 || op.W > layout.Width-op.X || op.H > layout.Height-op.Y {
			return nil, errors.New("invalid installer UI progress control")
		}
	}
	return &layout, nil
}

var uiLayoutOnce sync.Once
var cachedUILayout *uiLayout
var cachedUILayoutErr error

func bootstrapUILayout() (*uiLayout, error) {
	uiLayoutOnce.Do(func() { cachedUILayout, cachedUILayoutErr = parseUILayout(embeddedUILayout) })
	return cachedUILayout, cachedUILayoutErr
}
