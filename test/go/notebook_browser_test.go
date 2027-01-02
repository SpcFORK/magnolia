package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spcfork/magnolia/internal/websocket"
)

// This exercises the actual browser and worker using the Chrome DevTools DOM
// and input protocols. It does not inject JavaScript into the page.
func TestNotebookBrowser(t *testing.T) {
	if testing.Short() {
		t.Skip("real browser integration")
	}
	root := os.Getenv("MAGNOLIA_PAGES_DIR")
	if root == "" {
		t.Skip("set MAGNOLIA_PAGES_DIR to a staged site")
	}
	chrome := os.Getenv("CHROMIUM_PATH")
	if chrome == "" {
		var err error
		chrome, err = exec.LookPath("google-chrome")
		if err != nil {
			t.Skip("set CHROMIUM_PATH to a Chromium executable")
		}
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/magnolia/", http.StripPrefix("/magnolia/", http.FileServer(http.Dir(root))))
	var unexpected atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || strings.Contains(r.URL.Path, "/notebook/eval") {
			unexpected.Store(true)
		}
		mux.ServeHTTP(w, r)
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	profile := t.TempDir()
	cmd := exec.CommandContext(ctx, chrome, "--headless", "--no-sandbox", "--disable-dev-shm-usage",
		"--disable-background-networking", "--no-first-run", "--remote-debugging-port=0",
		"--remote-allow-origins=*", "--user-data-dir="+profile, server.URL+"/magnolia/notebook/")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()

	var port string
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if data, err := os.ReadFile(filepath.Join(profile, "DevToolsActivePort")); err == nil {
			port = strings.Split(string(data), "\n")[0]
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if _, err := strconv.Atoi(port); err != nil {
		t.Fatal("browser did not start a debugging endpoint")
	}
	client := http.Client{Timeout: 2 * time.Second}
	var targets []struct {
		Type      string `json:"type"`
		WebSocket string `json:"webSocketDebuggerUrl"`
	}
	for time.Now().Before(deadline) {
		resp, err := client.Get("http://127.0.0.1:" + port + "/json/list")
		if err == nil {
			err = json.NewDecoder(resp.Body).Decode(&targets)
			resp.Body.Close()
			if err == nil && len(targets) > 0 {
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	var socketURL string
	for _, target := range targets {
		if target.Type == "page" {
			socketURL = target.WebSocket
			break
		}
	}
	if socketURL == "" {
		t.Fatal("browser page target not found")
	}
	conn, _, err := websocket.DefaultDialer.Dial(socketURL, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	dev := &notebookCDP{t: t, conn: conn}
	dev.call("DOM.enable", nil, nil)
	dev.waitFor(".cell textarea", "")

	evaluate := func(source, want string) {
		t.Helper()
		input := dev.node(".cell textarea")
		dev.call("DOM.focus", map[string]any{"nodeId": input}, nil)
		dev.key("keyDown", "a", "KeyA", 2, 65)
		dev.key("keyUp", "a", "KeyA", 2, 65)
		dev.call("Input.insertText", map[string]any{"text": source}, nil)
		dev.click(".cell .bar button:nth-child(1)")
		dev.waitFor(".cell .out", want)
	}
	evaluate("println('héllo 世界')\n2 + 3 * 4", "héllo 世界\n→ 14")
	evaluate("std := import('std')\nstd.range(1, 5) |> std.map(fn(n) n * n)", "→ [1, 4, 9, 16]")
	evaluate("fn (", "parse")
	evaluate("import('missing-module')", "Module not found")
	evaluate("missingBuiltin()\nprintln('must not run')", "missingBuiltin is not a function")
	evaluate("x := 37", "→ 37")
	evaluate("x", "→ ?")
	dev.click(".cell .bar button:nth-child(1)")
	dev.click(".cell .bar button:nth-child(2)")
	dev.waitFor(".cell .out", "Stopped.")
	evaluate("6 * 7", "→ 42")
	dev.click("#add-cell")
	dev.waitFor(".cell:nth-child(3)", "")
	if unexpected.Load() {
		t.Fatal("notebook sent a non-GET or server-evaluation request")
	}
}

type notebookCDP struct {
	t    *testing.T
	conn *websocket.Conn
	id   int
}

func (c *notebookCDP) call(method string, params any, result any) {
	c.t.Helper()
	if err := c.tryCall(method, params, result); err != nil {
		c.t.Fatal(err)
	}
}

func (c *notebookCDP) tryCall(method string, params any, result any) error {
	c.t.Helper()
	c.id++
	if err := c.conn.WriteJSON(map[string]any{"id": c.id, "method": method, "params": params}); err != nil {
		return err
	}
	for {
		var msg struct {
			ID     int             `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := c.conn.ReadJSON(&msg); err != nil {
			return err
		}
		if msg.ID != c.id {
			continue
		}
		if msg.Error != nil {
			return fmt.Errorf("%s: %s", method, msg.Error.Message)
		}
		if result != nil {
			if err := json.Unmarshal(msg.Result, result); err != nil {
				return err
			}
		}
		return nil
	}
}

func (c *notebookCDP) node(selector string) int {
	c.t.Helper()
	var doc struct {
		Root struct {
			NodeID int `json:"nodeId"`
		} `json:"root"`
	}
	if c.tryCall("DOM.getDocument", map[string]any{"depth": 0}, &doc) != nil || doc.Root.NodeID == 0 {
		return 0
	}
	var found struct {
		NodeID int `json:"nodeId"`
	}
	if c.tryCall("DOM.querySelector", map[string]any{"nodeId": doc.Root.NodeID, "selector": selector}, &found) != nil {
		return 0
	}
	return found.NodeID
}

func (c *notebookCDP) waitFor(selector, text string) {
	c.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	last := ""
	for time.Now().Before(deadline) {
		node := c.node(selector)
		if node != 0 {
			if text == "" {
				return
			}
			var html struct {
				OuterHTML string `json:"outerHTML"`
			}
			c.call("DOM.getOuterHTML", map[string]any{"nodeId": node}, &html)
			last = html.OuterHTML
			if strings.Contains(last, text) {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	c.t.Fatalf("waiting for %s containing %q; got %q", selector, text, last)
}

func (c *notebookCDP) key(kind, key, code string, modifiers, virtualKey int) {
	c.t.Helper()
	c.call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": key, "code": code,
		"modifiers": modifiers, "windowsVirtualKeyCode": virtualKey}, nil)
}

func (c *notebookCDP) click(selector string) {
	c.t.Helper()
	node := c.node(selector)
	if node == 0 {
		c.t.Fatal("element not found: " + selector)
	}
	c.call("DOM.scrollIntoViewIfNeeded", map[string]any{"nodeId": node}, nil)
	var box struct {
		Model struct {
			Content []float64 `json:"content"`
		} `json:"model"`
	}
	c.call("DOM.getBoxModel", map[string]any{"nodeId": node}, &box)
	if len(box.Model.Content) < 8 {
		c.t.Fatal(fmt.Sprintf("no box for %s", selector))
	}
	p := box.Model.Content
	x, y := (p[0]+p[4])/2, (p[1]+p[5])/2
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		c.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y,
			"button": "left", "clickCount": 1}, nil)
	}
}
