package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMailboxOrderAndClose(t *testing.T) {
	m := newMailbox()
	for i := 0; i < 100; i++ {
		if !m.put(i) {
			t.Fatalf("put %d on an open mailbox failed", i)
		}
	}
	m.close()
	if m.put(100) {
		t.Fatal("put on a closed mailbox succeeded")
	}
	for i := 0; i < 100; i++ {
		v, ok := m.take()
		if !ok || v.(int) != i {
			t.Fatalf("take #%d = %v, %v; want %d, true (closed mailboxes drain first)", i, v, ok, i)
		}
	}
	if _, ok := m.take(); ok {
		t.Fatal("take on a drained, closed mailbox reported an item")
	}
}

func TestMailboxBlocksUntilPut(t *testing.T) {
	m := newMailbox()
	got := make(chan any, 1)
	go func() {
		v, _ := m.take()
		got <- v
	}()
	time.Sleep(10 * time.Millisecond)
	m.put("x")
	select {
	case v := <-got:
		if v != "x" {
			t.Fatalf("take = %v, want x", v)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("take did not wake up after put")
	}
}

func TestWireCopyIsDeep(t *testing.T) {
	inner := MakeList(MakeString("abc"), IntValue(1))
	orig := ObjectValue{"l": inner, "b": BufValue{Data: []byte{1, 2}}, "a": AtomValue("x")}
	cp, err := wireCopy(orig, 0)
	if err != nil {
		t.Fatal(err)
	}
	c := cp.(ObjectValue)
	(*(*c["l"].(*ListValue))[0].(*StringValue))[0] = 'Z'
	*c["l"].(*ListValue) = append(*c["l"].(*ListValue), null)
	c["b"].(BufValue).Data[0] = 9
	if s := string(*(*inner)[0].(*StringValue)); s != "abc" {
		t.Fatalf("mutating the copy changed the original string to %q", s)
	}
	if len(*inner) != 2 {
		t.Fatal("mutating the copy changed the original list")
	}
	if orig["b"].(BufValue).Data[0] != 1 {
		t.Fatal("mutating the copy changed the original buf")
	}
	if !c["a"].Eq(AtomValue("x")) {
		t.Fatal("atom did not survive the copy")
	}
}

func TestWireCopyRejectsFunctionsAndCycles(t *testing.T) {
	if _, err := wireCopy(ObjectValue{"f": BuiltinFnValue{name: "len"}}, 0); err == nil || !strings.Contains(err.Error(), "function") {
		t.Fatalf("copying a function: err = %v, want a function error", err)
	}
	cyc := MakeList()
	*cyc = append(*cyc, cyc)
	if _, err := wireCopy(cyc, 0); err == nil || !strings.Contains(err.Error(), "cyclic") {
		t.Fatalf("copying a cyclic list: err = %v, want a depth error", err)
	}
}

// runWorkerProgram evaluates src as an entry file (so workers can re-run
// it) and returns everything printed by the parent and its workers.
func runWorkerProgram(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "main.oak")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var out strings.Builder
	ctx := NewContext(dir)
	ctx.currentFile = path
	ctx.eng.entryFile = path
	ctx.eng.entryDone = make(chan struct{})
	ctx.SetPrintHook(func(b []byte) int {
		mu.Lock()
		defer mu.Unlock()
		out.Write(b)
		return len(b)
	})
	ctx.LoadBuiltins()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	done := make(chan error, 1)
	go func() {
		_, err := ctx.Eval(f)
		ctx.eng.markEntryDone()
		ctx.Wait()
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("program failed: %v", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("program did not finish (worker never exited?)")
	}
	mu.Lock()
	defer mu.Unlock()
	return out.String()
}

func TestWorkerRoundTrip(t *testing.T) {
	out := runWorkerProgram(t, `
worker := import('worker')
worker.task(:add, fn(p) p.a + p.b + worker.data().base)
if worker.main?() {
	true -> {
		w := worker.spawn({name: 'w', data: {base: 100}})
		w.onMessage(fn(m) {
			print('msg ' + string(m) + '\n')
			w.run(:add, {a: 1, b: 2}, fn(r) {
				print('add ' + string(r) + '\n')
				w.terminate()
			})
		})
		w.onExit(fn(code) print('exit ' + string(code) + '\n'))
		w.send(:ping)
	}
	_ -> worker.onMessage(fn(m, reply) reply([m, worker.context(), worker.name()]))
}
`)
	want := "msg [:ping, :nativeWorker, 'w']\nadd 103\nexit 0\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestWorkerTerminateStopsHotLoop(t *testing.T) {
	out := runWorkerProgram(t, `
worker := import('worker')
fn spin(n) spin(n + 1)
worker.task(:spin, fn(_) spin(0))
if worker.main?() {
	true -> {
		w := worker.spawn()
		w.run(:spin, ?, fn(r) print('settled ' + r.error + '\n'))
		w.onExit(fn(code) print('exit ' + string(code) + '\n'))
		worker.yield(fn() w.terminate())
	}
}
`)
	if out != "settled worker terminated\nexit 0\n" {
		t.Fatalf("output = %q", out)
	}
}

func TestRuntimeContextOnMain(t *testing.T) {
	expectProgramToReturn(t, "___runtime_context().context", AtomValue("native"))
	expectProgramToReturn(t, "___runtime_context().main", BoolValue(true))
	expectProgramToReturn(t, "___worker_data()", null)
	expectProgramToReturn(t, "___worker_on(:fetch, fn(e) ?).type", AtomValue("error"))
}
