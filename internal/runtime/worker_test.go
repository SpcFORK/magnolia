package runtime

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

func TestAtomicOps(t *testing.T) {
	expectProgramToReturn(t, `b := ___buf_shared(8)
[
	___atomic(:store, b, 0, 5)
	___atomic(:add, b, 0, 3)
	___atomic(:sub, b, 0, 1)
	___atomic(:load, b, 0)
	___atomic(:or, b, 1, 12)
	___atomic(:and, b, 1, 10)
	___atomic(:xor, b, 1, 15)
	___atomic(:exchange, b, 1, 99)
	___atomic(:cas, b, 1, 0, 1)
	___atomic(:cas, b, 1, 99, 1)
	___atomic(:load, b, 1)
	bufget(b, 0)
]`, MakeList(
		IntValue(5), IntValue(5), IntValue(8), IntValue(7),
		IntValue(0), IntValue(12), IntValue(8), IntValue(7),
		IntValue(99), IntValue(99), IntValue(1), IntValue(7),
	))
	// lanes wrap like a JS Int32Array
	expectProgramToReturn(t, `b := ___buf_shared(4)
___atomic(:store, b, 0, 2147483647)
___atomic(:add, b, 0, 1)
___atomic(:load, b, 0)`, IntValue(-2147483648))
	expectProgramToReturn(t, `type(___buf_shared(3))`, AtomValue("buf"))
	expectProgramToReturn(t, `buflen(___buf_shared(10))`, IntValue(10))
}

func TestAtomicErrors(t *testing.T) {
	for _, src := range []string{
		`___atomic(:load, ___buf_shared(4), 1)`,
		`___atomic(:load, ___buf_shared(4), -1)`,
		`___atomic(:frob, ___buf_shared(4), 0)`,
		`___atomic(:add, ___buf_shared(4), 0)`,
		`___atomic(:load, 'abcd', 0)`,
		`___buf_shared(-1)`,
		`___worker_lock('x', 3)`,
	} {
		ctx := NewContext("/tmp")
		ctx.LoadBuiltins()
		if _, err := ctx.Eval(strings.NewReader(src)); err == nil {
			t.Errorf("%s: expected a runtime error", src)
		}
	}
}

func TestSharedBufAcrossWorkers(t *testing.T) {
	src := `{ println: println } := import('std')
fn loop(n, b) if n > 0 {
	true -> {
		___atomic(:add, b, 0, 1)
		loop(n - 1, b)
	}
}
if ___runtime_context().main {
	true -> {
		b := ___buf_shared(4)
		state := { left: 4 }
		fn spawnOne(i) {
			h := ___worker_spawn({ name: 'w' })
			___worker_listen(h, fn(e) if e.type {
				:message -> {
					state.left := state.left - 1
					if state.left {
						0 -> println('atomic', ___atomic(:load, b, 0))
					}
				}
			})
			___worker_send(h, b)
		}
		spawnOne(0), spawnOne(1), spawnOne(2), spawnOne(3)
	}
	_ -> ___worker_self_listen(fn(e) if e.type {
		:message -> {
			loop(5000, e.data)
			___worker_self_post(:done)
			___worker_close()
		}
	})
}`
	if got := runWorkerProgram(t, src); got != "atomic 20000\n" {
		t.Fatalf("got %q, want %q", got, "atomic 20000\n")
	}
}

func TestWorkerLockFIFOAndCrashRelease(t *testing.T) {
	src := `{ println: println } := import('std')
if ___runtime_context().main {
	true -> {
		b := ___buf_shared(8)
		// main takes the lock first; workers queue behind it in spawn order
		___worker_lock('L', fn(release) {
			fn spawnOne(i) {
				h := ___worker_spawn({ name: 'w' + string(i), data: i })
				___worker_listen(h, fn(e) if e.type {
					:message -> println('got', e.data)
				})
				___worker_send(h, b)
				// wait until this worker is queued on L before spawning the next
				fn wait() if ___atomic(:load, b, 1) < i + 1 {
					true -> wait()
				}
				wait()
			}
			spawnOne(0), spawnOne(1), spawnOne(2)
			println('main releases')
			release()
		})
	}
	_ -> ___worker_self_listen(fn(e) if e.type {
		:message -> {
			b := e.data
			i := ___worker_data()
			___atomic(:add, b, 1, 1)
			___worker_lock('L', fn(release) {
				// lane 0 records acquisition order as base-10 digits
				___atomic(:store, b, 0, ___atomic(:load, b, 0) * 10 + i + 1)
				if i {
					1 -> {
						// a crashing holder must release the lock
						___worker_close()
						crash.here
					}
				}
				___worker_self_post([i, ___atomic(:load, b, 0)])
				release()
				___worker_close()
			})
		}
	})
}`
	got := runWorkerProgram(t, src)
	for _, line := range []string{"main releases\n", "got [0, 1]\n", "got [2, 123]\n"} {
		if !strings.Contains(got, line) {
			t.Fatalf("missing %q in output:\n%s", line, got)
		}
	}
}

func TestWorkerSchedulersAndSerializationFailures(t *testing.T) {
	src, err := os.ReadFile("test/fixtures/worker-scheduler.oak")
	if err != nil {
		t.Fatal(err)
	}
	out := runWorkerProgram(t, string(src))
	want := "bad payload error\nbusy after rejection 0\nbad result error\nbounded [2, 4, 6, 8, 10]\nlatest [3, 60]\nclosed error\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestWorkerBoundedMapPoolClose(t *testing.T) {
	out := runWorkerProgram(t, `
worker := import('worker')
worker.task(:double, fn(n) n * 2)
if worker.main?() {
  true -> {
    p := worker.pool({size: 1})
    p.mapBounded(:double, [1, 2, 3, 4], 1, fn(values) {
      print('results ' + string([values.0.type, values.1.type, values.2.type, values.3.type]) + '\n')
    })
    p.close()
  }
}
`)
	if out != "results [:error, :error, :error, :error]\n" {
		t.Fatalf("output = %q", out)
	}
}

func TestWorkerManualGUIPumpDuringEntry(t *testing.T) {
	src, err := os.ReadFile("test/fixtures/worker-gui-pump.oak")
	if err != nil {
		t.Fatal(err)
	}
	out := runWorkerProgram(t, string(src))
	want := "during entry [[2, 4, 6, 8, 10], false, true]\ndetached true\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}

func TestMailboxTryTake(t *testing.T) {
	m := newMailbox()
	if _, ok := m.tryTake(); ok {
		t.Fatal("empty mailbox returned an item")
	}
	m.put(1)
	m.put(2)
	m.close()
	for _, want := range []int{1, 2} {
		v, ok := m.tryTake()
		if !ok || v != want {
			t.Fatalf("tryTake = %v, %v; want %d, true", v, ok, want)
		}
	}
	if _, ok := m.tryTake(); ok {
		t.Fatal("closed drained mailbox returned an item")
	}
}

func TestWorkerManualPumpOrderAndExit(t *testing.T) {
	out := runWorkerProgram(t, `
worker := import('worker')
worker.task(:double, fn(n) n * 2)
if worker.main?() {
  true -> {
    w := worker.spawn({manual: true})
    state := { values: [], exit: ?, max: 0, inside: false, bad: false }
    w.onExit(fn(code) {
      if !state.inside -> state.bad <- true
      state.exit <- code
    })
    w.run(:double, 1, fn(v) {
      if !state.inside -> state.bad <- true
      state.values <- state.values << v
    })
    w.run(:double, 2, fn(v) {
      if !state.inside -> state.bad <- true
      state.values <- state.values << v
      w.terminate()
    })
    deadline := nanotime() + 5000000000
    fn loop() if state.exit = ? & nanotime() < deadline -> {
      state.inside <- true
      n := w.pump(1)
      state.inside <- false
      if n > state.max -> state.max <- n
      loop()
    }
    loop()
    if state.exit = ? -> w.terminate()
    print('manual ' + string([state.values, state.exit, state.max, state.bad, w.pump(1)]) + '\n')
  }
}
`)
	want := "manual [[2, 4], 0, 1, false, 0]\n"
	if out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}
}
