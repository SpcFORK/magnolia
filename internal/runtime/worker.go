package runtime

// Worker contexts for the native engine.
//
// A worker is an isolated engine (its own scope, import cache, fd/chan/wasm
// tables) running a Magnolia program -- by default the same entry file as its
// parent -- on its own goroutine. The only link between parent and worker is
// a pair of unbounded mailboxes; every value crossing the link is deep-copied
// at send time (Oak strings, lists and objects are mutable, so sharing them
// between engines would race). This is the native counterpart of the
// browser's Worker / SharedWorker and Node's worker_threads, surfaced through
// the same ___worker_* builtins the JS runtime implements, so lib/worker.oak
// and every program built on it behave identically on all hosts.
//
// Lifetime mirrors Node: a parent stays alive while any worker it spawned is
// running; a worker that listens for parent messages runs until the parent
// terminates it or it calls ___worker_close().

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"unsafe"
)

// maxWireDepth bounds deep copies so cyclic values fail with an error instead
// of overflowing the goroutine stack.
const maxWireDepth = 10000

// mailbox is an unbounded, closable FIFO. Senders never block (a worker that
// posts results to a parent that never listens must still be able to finish),
// receivers block until an item arrives or the mailbox is closed and drained.
type mailbox struct {
	mu     sync.Mutex
	items  []any
	notify chan struct{}
	closed bool
}

func newMailbox() *mailbox {
	return &mailbox{notify: make(chan struct{}, 1)}
}

// put enqueues v; it reports false when the mailbox is already closed.
func (m *mailbox) put(v any) bool {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return false
	}
	m.items = append(m.items, v)
	m.mu.Unlock()
	select {
	case m.notify <- struct{}{}:
	default:
	}
	return true
}

func (m *mailbox) close() {
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	select {
	case m.notify <- struct{}{}:
	default:
	}
}

// take blocks for the next item; ok is false once closed and drained.
func (m *mailbox) take() (v any, ok bool) {
	for {
		m.mu.Lock()
		if len(m.items) > 0 {
			v = m.items[0]
			m.items[0] = nil
			m.items = m.items[1:]
			m.mu.Unlock()
			return v, true
		}
		if m.closed {
			m.mu.Unlock()
			return nil, false
		}
		m.mu.Unlock()
		<-m.notify
	}
}

// tryTake removes one queued item without waiting for the producer.
func (m *mailbox) tryTake() (any, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.items) == 0 {
		return nil, false
	}
	v := m.items[0]
	m.items[0] = nil
	m.items = m.items[1:]
	return v, true
}

func (m *mailbox) isClosed() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.closed
}

// workerEvent is what a worker reports to its parent.
type workerEvent struct {
	kind       string // message | error | exit
	data       Value
	code       int
	terminated bool
}

func (e workerEvent) object() ObjectValue {
	switch e.kind {
	case "message":
		return ObjectValue{"type": AtomValue("message"), "data": e.data, "port": IntValue(0)}
	case "error":
		return ObjectValue{"type": AtomValue("error"), "error": e.data, "kind": AtomValue(classifyReason(string(*e.data.(*StringValue))))}
	default:
		return ObjectValue{"type": AtomValue("exit"), "code": IntValue(e.code), "terminated": BoolValue(e.terminated)}
	}
}

// workerLink joins a parent engine to one worker engine.
type workerLink struct {
	id         int64
	name       string
	file       string
	data       Value // owned by the worker (copied at spawn)
	toWorker   *mailbox
	toParent   *mailbox
	child      *engine
	alive      atomic.Bool
	terminated atomic.Bool
	listening  atomic.Bool // parent-side listener installed
	manual     atomic.Bool // parent drains messages on its owning context
	selfListen atomic.Bool // worker-side listener installed
}

// wireCopy deep-copies v for transfer to another engine.
func wireCopy(v Value, depth int) (Value, error) {
	if depth > maxWireDepth {
		return nil, fmt.Errorf("worker message is nested more than %d levels deep (cyclic value?)", maxWireDepth)
	}
	switch x := v.(type) {
	case nil:
		return null, nil
	case NullValue, EmptyValue, IntValue, FloatValue, BoolValue, AtomValue, PointerValue:
		return x, nil
	case *StringValue:
		b := make([]byte, len(*x))
		copy(b, *x)
		s := StringValue(b)
		return &s, nil
	case BufValue:
		if x.Shared {
			return x, nil // shared memory: same bytes in every engine
		}
		b := make([]byte, len(x.Data))
		copy(b, x.Data)
		return BufValue{Data: b}, nil
	case *ListValue:
		out := make(ListValue, len(*x))
		for i, el := range *x {
			c, err := wireCopy(el, depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = c
		}
		return &out, nil
	case ObjectValue:
		out := make(ObjectValue, len(x))
		for k, el := range x {
			c, err := wireCopy(el, depth+1)
			if err != nil {
				return nil, err
			}
			out[k] = c
		}
		return out, nil
	case FnValue, *FnValue, BuiltinFnValue, *BuiltinFnValue:
		return nil, fmt.Errorf("cannot send a function to another context")
	default:
		return nil, fmt.Errorf("cannot send a %s to another context", v)
	}
}

// markEntryDone releases worker events held until the entry program's
// top-level evaluation finished. Idempotent.
func (e *engine) markEntryDone() {
	e.entryDoneOnce.Do(func() {
		if e.entryDone != nil {
			close(e.entryDone)
		}
	})
}

// awaitEntry blocks until the entry program's top level has returned.
func (e *engine) awaitEntry() {
	if ch := e.entryDone; ch != nil {
		<-ch
	}
}

func (c *Context) workerContextName() string {
	if c.eng.self != nil {
		return "nativeWorker"
	}
	return "native"
}

// oakRuntimeContext implements ___runtime_context(): which kind of runtime
// context this program is executing in, and what it can do there. The JS
// runtime answers the same question for browsers, workers, worklets and Node.
func (c *Context) oakRuntimeContext(args []Value) (Value, *runtimeError) {
	self := c.eng.self
	name := ""
	if self != nil {
		name = self.name
	}
	return ObjectValue{
		"context":      AtomValue(c.workerContextName()),
		"host":         AtomValue("native"),
		"main":         BoolValue(self == nil),
		"worker":       BoolValue(self != nil),
		"worklet":      BoolValue(false),
		"spawn":        BoolValue(true),
		"sharedMemory": BoolValue(true),
		"cores":        IntValue(runtime.NumCPU()),
		"entry":        MakeString(c.eng.entryFile),
		"name":         MakeString(name),
	}, nil
}

func (c *Context) workerFromHandle(v Value, fnName string) (*workerLink, *runtimeError) {
	obj, ok := v.(ObjectValue)
	if ok {
		if t, ok := obj["type"].(AtomValue); ok && t == "worker" {
			if id, ok := obj["id"].(IntValue); ok {
				c.eng.workerLock.Lock()
				link := c.eng.workers[int64(id)]
				c.eng.workerLock.Unlock()
				if link != nil {
					return link, nil
				}
				return nil, &runtimeError{reason: fmt.Sprintf("%s: unknown worker %d", fnName, id)}
			}
		}
	}
	return nil, &runtimeError{reason: fmt.Sprintf("%s expects a worker handle, got %s", fnName, v)}
}

func workerOptString(obj ObjectValue, key string) string {
	if s, ok := obj[key].(*StringValue); ok {
		return string(*s)
	}
	return ""
}

// oakWorkerSpawn implements ___worker_spawn(opts): start a worker running
// opts.file (default: this program's entry) with opts.data available to it
// through ___worker_data(). Returns {type: :worker, id} or an error object.
func (c *Context) oakWorkerSpawn(args []Value) (Value, *runtimeError) {
	opts := ObjectValue{}
	if len(args) > 0 {
		if o, ok := args[0].(ObjectValue); ok {
			opts = o
		}
	}
	if b, ok := opts["shared"].(BoolValue); ok && bool(b) {
		return errObj("shared workers are only available in browser contexts"), nil
	}
	file := workerOptString(opts, "file")
	var src []byte
	if file == "" {
		file = c.eng.entryFile
		src = c.eng.entrySource
	} else if !filepath.IsAbs(file) {
		file = filepath.Join(c.rootPath, file)
	}
	if file == "" && src == nil {
		return errObj("cannot spawn a worker: this program has no entry file (pass {file: ...})"), nil
	}
	if src == nil {
		if _, err := os.Stat(file); err != nil {
			return errObj(fmt.Sprintf("cannot spawn a worker: could not open %s", file)), nil
		}
	}
	var data Value = null
	if d, ok := opts["data"]; ok {
		cp, err := wireCopy(d, 0)
		if err != nil {
			return errObj(err.Error()), nil
		}
		data = cp
	}

	link := &workerLink{
		name:     workerOptString(opts, "name"),
		file:     file,
		data:     data,
		toWorker: newMailbox(),
		toParent: newMailbox(),
	}
	link.alive.Store(true)

	// two engines now evaluate concurrently: scopes must take their locks
	engConcurrent.Store(true)
	c.eng.concurrent = true

	rootDir := filepath.Dir(file)
	if file == "" {
		rootDir = c.rootPath
	}
	child := NewContext(rootDir)
	child.currentFile = file
	child.eng.entryFile = file
	child.eng.entrySource = src
	child.eng.argsOverride = c.eng.argsOverride
	child.eng.detailProfile.Store(c.eng.detailProfile.Load())
	child.eng.self = link
	child.eng.entryDone = make(chan struct{})
	child.eng.concurrent = true
	child.eng.printHook = c.eng.printHook
	child.eng.inputHook = c.eng.inputHook
	child.eng.reportErr = func(err error) {
		if !link.terminated.Load() {
			link.toParent.put(workerEvent{kind: "error", data: MakeString(err.Error())})
		}
	}
	link.child = child.eng

	c.eng.workerLock.Lock()
	if c.eng.workers == nil {
		c.eng.workers = map[int64]*workerLink{}
	}
	c.eng.nextWorkerID++
	link.id = c.eng.nextWorkerID
	c.eng.workers[link.id] = link
	c.eng.workerLock.Unlock()

	c.eng.Add(1) // the parent stays alive while its worker runs
	go func() {
		defer c.eng.Done()
		code := 0
		child.LoadBuiltins()
		var reader io.Reader
		if src != nil {
			reader = bytes.NewReader(src)
		} else if f, err := os.Open(file); err == nil {
			defer f.Close()
			reader = f
		} else {
			child.eng.reportErr(err)
			code = 1
		}
		if reader != nil {
			_, err := child.Eval(reader)
			child.eng.markEntryDone()
			if err != nil {
				child.eng.reportErr(err)
				code = 1
			}
			child.Wait()
		}
		child.eng.markEntryDone()
		link.alive.Store(false)
		link.toWorker.close()
		// a parent-terminated worker exits cleanly (its interrupted
		// evaluation is not an error), matching the JS runtime
		terminated := link.terminated.Load()
		if terminated {
			code = 0
		}
		link.toParent.put(workerEvent{kind: "exit", code: code, terminated: terminated})
		link.toParent.close()
	}()

	return ObjectValue{"type": AtomValue("worker"), "id": IntValue(link.id)}, nil
}

// oakWorkerSend implements ___worker_send(worker, msg) -> bool.
func (c *Context) oakWorkerSend(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_send", args, 2); err != nil {
		return nil, err
	}
	link, rerr := c.workerFromHandle(args[0], "___worker_send")
	if rerr != nil {
		return nil, rerr
	}
	msg, err := wireCopy(args[1], 0)
	if err != nil {
		return errObj(err.Error()), nil
	}
	return BoolValue(link.toWorker.put(msg)), nil
}

// oakWorkerListen implements ___worker_listen(worker, fn(evt)): deliver every
// event of the worker -- {type: :message, data}, {type: :error, error} and the
// final {type: :exit, code} -- to fn. Events that arrived before a listener
// was installed are queued, not lost. With manual=true the caller instead
// retrieves events through ___worker_poll and invokes its listener itself.
func (c *Context) oakWorkerListen(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_listen", args, 2); err != nil {
		return nil, err
	}
	link, rerr := c.workerFromHandle(args[0], "___worker_listen")
	if rerr != nil {
		return nil, rerr
	}
	cb := args[1]
	if !c.isCallableValue(cb) {
		return nil, &runtimeError{reason: fmt.Sprintf("___worker_listen callback must be a function, got %s", cb)}
	}
	if !link.listening.CompareAndSwap(false, true) {
		return errObj("worker already has a listener"), nil
	}
	if len(args) > 2 {
		if manual, ok := args[2].(BoolValue); ok && bool(manual) {
			link.manual.Store(true)
			return null, nil
		}
	}
	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		c.eng.awaitEntry()
		for {
			item, ok := link.toParent.take()
			if !ok {
				return
			}
			ev := item.(workerEvent)
			if _, err := c.EvalFnValueAsync(cb, false, ev.object()); err != nil {
				c.eng.reportErr(err)
			}
		}
	}()
	return null, nil
}

// oakWorkerPoll returns one event for an explicitly manual listener, or null
// if none is ready. It never evaluates Oak on the producer's goroutine.
func (c *Context) oakWorkerPoll(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_poll", args, 1); err != nil {
		return nil, err
	}
	link, rerr := c.workerFromHandle(args[0], "___worker_poll")
	if rerr != nil {
		return nil, rerr
	}
	if !link.manual.Load() {
		return errObj("worker listener is not manual"), nil
	}
	item, ok := link.toParent.tryTake()
	if !ok {
		return null, nil
	}
	return item.(workerEvent).object(), nil
}

// oakWorkerTerminate implements ___worker_terminate(worker) -> bool. The
// worker's inbox is closed and its interpreter is stopped at the next
// evaluation step, so even a worker spinning in a hot loop exits.
func (c *Context) oakWorkerTerminate(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_terminate", args, 1); err != nil {
		return nil, err
	}
	link, rerr := c.workerFromHandle(args[0], "___worker_terminate")
	if rerr != nil {
		return nil, rerr
	}
	if !link.terminated.CompareAndSwap(false, true) {
		return BoolValue(false), nil
	}
	link.toWorker.close()
	if link.child != nil {
		link.child.steps.Store(2)
		link.child.stepBudget.Store(1)
	}
	return BoolValue(link.alive.Load()), nil
}

// oakWorkerList implements ___worker_list(): {workers: [{id, name, file,
// alive}]} for every worker this engine spawned that has not been reaped.
func (c *Context) oakWorkerList(args []Value) (Value, *runtimeError) {
	c.eng.workerLock.Lock()
	ids := make([]int64, 0, len(c.eng.workers))
	for id, link := range c.eng.workers {
		if !link.alive.Load() && link.toParent.isClosed() && !link.listening.Load() {
			delete(c.eng.workers, id) // finished and nobody will read its events
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make(ListValue, 0, len(ids))
	for _, id := range ids {
		link := c.eng.workers[id]
		out = append(out, ObjectValue{
			"id":    IntValue(id),
			"kind":  AtomValue("dedicated"),
			"name":  MakeString(link.name),
			"file":  MakeString(link.file),
			"alive": BoolValue(link.alive.Load()),
		})
	}
	c.eng.workerLock.Unlock()
	return ObjectValue{"workers": &out}, nil
}

func (c *Context) requireWorkerSelf(fnName string) (*workerLink, *runtimeError) {
	if c.eng.self == nil {
		return nil, &runtimeError{reason: fmt.Sprintf("%s: not running in a worker context", fnName)}
	}
	return c.eng.self, nil
}

// oakWorkerSelfPost implements ___worker_self_post(msg[, port]) -> bool: send
// msg to the parent. (port addresses SharedWorker connections in browsers;
// a native worker has exactly one peer, its parent.)
func (c *Context) oakWorkerSelfPost(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_self_post", args, 1); err != nil {
		return nil, err
	}
	link, rerr := c.requireWorkerSelf("___worker_self_post")
	if rerr != nil {
		return nil, rerr
	}
	if link.terminated.Load() {
		return BoolValue(false), nil
	}
	msg, err := wireCopy(args[0], 0)
	if err != nil {
		return errObj(err.Error()), nil
	}
	return BoolValue(link.toParent.put(workerEvent{kind: "message", data: msg})), nil
}

// oakWorkerSelfListen implements ___worker_self_listen(fn(evt)): deliver
// every message from the parent as {type: :message, data, port: 0}.
// Messages sent before the listener existed are queued.
func (c *Context) oakWorkerSelfListen(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_self_listen", args, 1); err != nil {
		return nil, err
	}
	link, rerr := c.requireWorkerSelf("___worker_self_listen")
	if rerr != nil {
		return nil, rerr
	}
	cb := args[0]
	if !c.isCallableValue(cb) {
		return nil, &runtimeError{reason: fmt.Sprintf("___worker_self_listen callback must be a function, got %s", cb)}
	}
	if !link.selfListen.CompareAndSwap(false, true) {
		return errObj("worker already has a message listener"), nil
	}
	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		c.eng.awaitEntry()
		for {
			msg, ok := link.toWorker.take()
			if !ok {
				return
			}
			evt := ObjectValue{"type": AtomValue("message"), "data": msg.(Value), "port": IntValue(0)}
			if _, err := c.EvalFnValueAsync(cb, false, evt); err != nil {
				c.eng.reportErr(err)
			}
		}
	}()
	return null, nil
}

// oakWorkerData implements ___worker_data(): the data passed at spawn, or ?.
func (c *Context) oakWorkerData(args []Value) (Value, *runtimeError) {
	if c.eng.self == nil || c.eng.self.data == nil {
		return null, nil
	}
	return c.eng.self.data, nil
}

// oakWorkerClose implements ___worker_close(): stop listening to the parent,
// letting this worker exit once its pending work drains.
func (c *Context) oakWorkerClose(args []Value) (Value, *runtimeError) {
	if c.eng.self == nil {
		return BoolValue(false), nil
	}
	c.eng.self.toWorker.close()
	return BoolValue(true), nil
}

// oakWorkerYield implements ___worker_yield(fn[, micro]): run fn
// asynchronously, after the current callback returns. Browsers distinguish
// micro- from macrotasks; the native event loop has a single queue.
func (c *Context) oakWorkerYield(args []Value) (Value, *runtimeError) {
	if len(args) < 1 || !c.isCallableValue(args[0]) {
		return nil, &runtimeError{reason: "___worker_yield expects a function"}
	}
	cb := args[0]
	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		c.eng.awaitEntry()
		if _, err := c.EvalFnValueAsync(cb, false); err != nil {
			c.eng.reportErr(err)
		}
	}()
	return null, nil
}

// browser-only worker surfaces: ServiceWorker registration and events,
// worklets. Registered natively (returning error objects) so every host
// exposes the same builtin set and feature detection is uniform.
func (c *Context) browserOnly(name string) builtinFn {
	return func(args []Value) (Value, *runtimeError) {
		return errObj(fmt.Sprintf("%s is only available in browser contexts (running in %s)", name, c.workerContextName())), nil
	}
}

// ---------------------------------------------------------------------------
// Shared memory and atomics
// ---------------------------------------------------------------------------

// oakBufShared implements ___buf_shared(n): a zeroed buf whose bytes are
// shared, not copied, when sent to another worker (the native counterpart of
// a SharedArrayBuffer). The backing store is allocated as 64-bit words so
// every 32-bit atomic lane is aligned.
func (c *Context) oakBufShared(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___buf_shared", args, 1); err != nil {
		return nil, err
	}
	n, ok := args[0].(IntValue)
	if !ok || n < 0 {
		return nil, &runtimeError{reason: fmt.Sprintf("shared buf size must be a non-negative int, got %s", args[0])}
	}
	if n == 0 {
		return BufValue{Data: []byte{}, Shared: true}, nil
	}
	words := make([]uint64, (int(n)+7)/8)
	data := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), int(n))
	return BufValue{Data: data, Shared: true}, nil
}

// oakAtomic implements ___atomic(op, buf, lane[, a[, b]]): a sequentially
// consistent operation on 32-bit signed lane `lane` (bytes 4*lane..4*lane+3,
// little-endian) of buf, mirroring JS Atomics on an Int32Array view.
//
//	:load                 -> value
//	:store v              -> v
//	:add/:sub/:and/:or/:xor/:exchange v -> previous value
//	:cas expected v       -> previous value (stored only when it matched)
func (c *Context) oakAtomic(args []Value) (Value, *runtimeError) {
	if len(args) < 3 {
		return nil, &runtimeError{reason: "___atomic expects (op, buf, lane, ...)"}
	}
	op, ok := args[0].(AtomValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("___atomic op must be an atom, got %s", args[0])}
	}
	b, ok := args[1].(BufValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("___atomic expects a buf, got %s", args[1])}
	}
	lane, ok := args[2].(IntValue)
	if !ok || lane < 0 || int(lane)*4+4 > len(b.Data) {
		return nil, &runtimeError{reason: fmt.Sprintf("___atomic lane %s out of range (%d lanes)", args[2], len(b.Data)/4)}
	}
	addr := unsafe.Pointer(&b.Data[int(lane)*4])
	if uintptr(addr)%4 != 0 {
		return nil, &runtimeError{reason: "___atomic needs a 4-byte aligned buf (use worker.sharedBuf)"}
	}
	p := (*int32)(addr)
	arg := func(i int) (int32, *runtimeError) {
		if len(args) <= i {
			return 0, &runtimeError{reason: fmt.Sprintf("___atomic %s needs an operand", op)}
		}
		switch v := args[i].(type) {
		case IntValue:
			return int32(v), nil
		case FloatValue:
			return int32(int64(v)), nil
		}
		return 0, &runtimeError{reason: fmt.Sprintf("___atomic operand must be an int, got %s", args[i])}
	}
	rmw := func(f func(old, v int32) int32) (Value, *runtimeError) {
		v, err := arg(3)
		if err != nil {
			return nil, err
		}
		for {
			old := atomic.LoadInt32(p)
			if atomic.CompareAndSwapInt32(p, old, f(old, v)) {
				return IntValue(old), nil
			}
		}
	}
	switch op {
	case "load":
		return IntValue(atomic.LoadInt32(p)), nil
	case "store":
		v, err := arg(3)
		if err != nil {
			return nil, err
		}
		atomic.StoreInt32(p, v)
		return IntValue(v), nil
	case "add":
		return rmw(func(o, v int32) int32 { return o + v })
	case "sub":
		return rmw(func(o, v int32) int32 { return o - v })
	case "and":
		return rmw(func(o, v int32) int32 { return o & v })
	case "or":
		return rmw(func(o, v int32) int32 { return o | v })
	case "xor":
		return rmw(func(o, v int32) int32 { return o ^ v })
	case "exchange":
		return rmw(func(_, v int32) int32 { return v })
	case "cas":
		expected, err := arg(3)
		if err != nil {
			return nil, err
		}
		v, err := arg(4)
		if err != nil {
			return nil, err
		}
		for {
			old := atomic.LoadInt32(p)
			if old != expected {
				return IntValue(old), nil
			}
			if atomic.CompareAndSwapInt32(p, old, v) {
				return IntValue(old), nil
			}
		}
	}
	return nil, &runtimeError{reason: fmt.Sprintf("___atomic: unknown op %s", op)}
}

// ---------------------------------------------------------------------------
// Named locks (Web Locks API counterpart)
// ---------------------------------------------------------------------------

// namedLocks is process-wide, so a lock name means the same lock in every
// worker engine -- like navigator.locks across a page and its workers.
var namedLocks = struct {
	sync.Mutex
	m map[string]*namedLock
}{m: map[string]*namedLock{}}

type namedLock struct {
	waiters []func()
}

// lockAcquire calls grant once the named lock is held by the caller (FIFO).
func lockAcquire(name string, grant func()) {
	namedLocks.Lock()
	l, held := namedLocks.m[name]
	if !held {
		namedLocks.m[name] = &namedLock{}
		namedLocks.Unlock()
		grant()
		return
	}
	l.waiters = append(l.waiters, grant)
	namedLocks.Unlock()
}

// lockRelease hands the lock to the next waiter or frees it.
func lockRelease(name string) {
	namedLocks.Lock()
	l := namedLocks.m[name]
	if l == nil {
		namedLocks.Unlock()
		return
	}
	if len(l.waiters) == 0 {
		delete(namedLocks.m, name)
		namedLocks.Unlock()
		return
	}
	next := l.waiters[0]
	l.waiters = l.waiters[1:]
	namedLocks.Unlock()
	next()
}

// oakWorkerLock implements ___worker_lock(name, fn(release)): run fn once
// the named lock is held; the lock is held until release() is called.
func (c *Context) oakWorkerLock(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___worker_lock", args, 2); err != nil {
		return nil, err
	}
	nameVal, ok := args[0].(*StringValue)
	if !ok {
		if a, isAtom := args[0].(AtomValue); isAtom {
			nameVal = MakeString(string(a))
		} else {
			return nil, &runtimeError{reason: fmt.Sprintf("___worker_lock name must be a string, got %s", args[0])}
		}
	}
	name := string(*nameVal)
	cb := args[1]
	if !c.isCallableValue(cb) {
		return nil, &runtimeError{reason: fmt.Sprintf("___worker_lock callback must be a function, got %s", cb)}
	}
	c.eng.Add(1)
	lockAcquire(name, func() {
		go func() {
			defer c.eng.Done()
			c.eng.awaitEntry()
			var once sync.Once
			release := BuiltinFnValue{name: "release", fn: func(_ []Value) (Value, *runtimeError) {
				released := false
				once.Do(func() {
					released = true
					lockRelease(name)
				})
				return BoolValue(released), nil
			}}
			if _, err := c.EvalFnValueAsync(cb, false, release); err != nil {
				c.eng.reportErr(err)
				once.Do(func() { lockRelease(name) }) // a crashed holder must not deadlock others
			}
		}()
	})
	return null, nil
}

func (c *Context) loadWorkerBuiltins() {
	c.LoadFunc("___runtime_context", c.oakRuntimeContext)
	c.LoadFunc("___worker_spawn", c.oakWorkerSpawn)
	c.LoadFunc("___worker_send", c.oakWorkerSend)
	c.LoadFunc("___worker_listen", c.oakWorkerListen)
	c.LoadFunc("___worker_poll", c.oakWorkerPoll)
	c.LoadFunc("___worker_terminate", c.oakWorkerTerminate)
	c.LoadFunc("___worker_list", c.oakWorkerList)
	c.LoadFunc("___worker_self_post", c.oakWorkerSelfPost)
	c.LoadFunc("___worker_self_listen", c.oakWorkerSelfListen)
	c.LoadFunc("___worker_data", c.oakWorkerData)
	c.LoadFunc("___worker_close", c.oakWorkerClose)
	c.LoadFunc("___worker_yield", c.oakWorkerYield)
	c.LoadFunc("___worker_lock", c.oakWorkerLock)
	c.LoadFunc("___buf_shared", c.oakBufShared)
	c.LoadFunc("___atomic", c.oakAtomic)
	for _, name := range []string{"___worker_register_service", "___worker_on", "___worker_add_worklet", "___worker_register_worklet"} {
		c.LoadFunc(name, c.browserOnly(name))
	}
}
