package main

import (
	"bufio"
	"bytes"
	"context"
	crand "crypto/rand"
	"crypto/tls"
	"fmt"
	"io"
	"io/ioutil"
	"math"
	"math/rand"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	utf16pkg "unicode/utf16"
	"unsafe"

	"github.com/spcfork/magnolia/internal/websocket"
)

func (c *Context) requireArgLen(fnName string, args []Value, count int) *runtimeError {
	if len(args) < count {
		return &runtimeError{
			reason: fmt.Sprintf("%s requires %d arguments, got %d", fnName, count, len(args)),
		}
	}

	return nil
}

type builtinFn func([]Value) (Value, *runtimeError)

type BuiltinFnValue struct {
	name string
	fn   builtinFn
	// These host primitives inspect values without invoking nested callbacks.
	shallowArgs bool
}

func (v BuiltinFnValue) String() string {
	return fmt.Sprintf("fn %s { <native fn> }", v.name)
}
func (v BuiltinFnValue) Eq(u Value) bool {
	if _, ok := u.(EmptyValue); ok {
		return true
	}

	if w, ok := u.(BuiltinFnValue); ok {
		return v.name == w.name
	}
	return false
}

func (c *Context) LoadFunc(name string, fn builtinFn) {
	c.scope.put(name, BuiltinFnValue{
		name: name,
		fn:   fn,
	})
}

// loadShallowFunc is restricted to builtins that never call nested closures.
// User-registered LoadFunc values retain full recursive VM interop by default.
func (c *Context) loadShallowFunc(name string, fn builtinFn) {
	c.scope.put(name, BuiltinFnValue{name: name, fn: fn, shallowArgs: true})
}

func (c *Context) LoadBuiltins() {
	// global initializations
	rand.Seed(time.Now().UnixNano())

	// core language and reflection
	c.LoadFunc("import", c.oakImport)
	c.loadShallowFunc("int", c.oakInt)
	c.loadShallowFunc("float", c.oakFloat)
	c.LoadFunc("atom", c.oakAtom)
	c.loadShallowFunc("string", c.oakString)
	c.loadShallowFunc("codepoint", c.oakCodepoint)
	c.loadShallowFunc("char", c.oakChar)
	c.loadShallowFunc("type", c.oakType)
	c.LoadFunc("name", c.oakName)
	c.LoadFunc("csof", c.oakClassMatch)
	c.loadShallowFunc("len", c.oakLen)
	c.loadShallowFunc("keys", c.oakKeys)
	c.LoadFunc("___stdlibs", c.oakStdlibs)

	// os interfaces
	c.LoadFunc("args", c.oakArgs)
	c.LoadFunc("env", c.oakEnv)
	c.LoadFunc("time", c.oakTime)
	c.LoadFunc("nanotime", c.oakNanotime)
	c.LoadFunc("rand", c.oakRand)
	c.LoadFunc("srand", c.oakSrand)
	c.LoadFunc("wait", c.callbackify(c.oakWait))
	c.LoadFunc("exit", c.oakExit)
	c.LoadFunc("exec", c.callbackify(c.oakExec))
	c.LoadFunc("sysproc", c.oakSysProc)
	c.LoadFunc("syscall", c.oakSyscall)
	c.LoadFunc("win_msg_loop", c.oakWinMsgLoop)
	c.LoadFunc("utf16", c.oakUTF16)
	c.LoadFunc("bits", c.oakBits)
	c.LoadFunc("addr", c.oakAddr)
	// executable-memory bridge for lib/jit.oak runtime value specialization
	c.LoadFunc("___runtime_jit_compile", c.oakRuntimeJITCompile)
	c.LoadFunc("___runtime_jit_call", c.oakRuntimeJITCall)
	c.LoadFunc("___runtime_jit_call_many", c.oakRuntimeJITCallMany)
	c.LoadFunc("___runtime_jit_free", c.oakRuntimeJITFree)
	c.LoadFunc("pointer", c.oakPointer) // convert integer or string to a pointer value
	c.LoadFunc("memread", c.oakMemRead)
	c.LoadFunc("memwrite", c.oakMemWrite)
	c.LoadFunc("buf", c.oakBuf)
	c.LoadFunc("bufget", c.oakBufGet)
	c.LoadFunc("bufset", c.oakBufSet)
	c.LoadFunc("buflen", c.oakBufLen)
	c.LoadFunc("go", c.oakGo)
	c.LoadFunc("go_future", c.oakGoFuture)
	c.LoadFunc("lock_thread", c.oakLockThread)
	c.LoadFunc("unlock_thread", c.oakUnlockThread)
	c.LoadFunc("make_chan", c.oakMakeChan)
	c.LoadFunc("chan_send", c.oakChanSend)
	c.LoadFunc("chan_recv", c.oakChanRecv)
	c.LoadFunc("chan_try_recv", c.oakChanTryRecv)
	c.LoadFunc("chan_try_send", c.oakChanTrySend)
	c.LoadFunc("___class_make", c.oakClassMake)
	c.LoadFunc("___class_build", c.oakClassBuild)

	// i/o interfaces
	c.LoadFunc("input", c.callbackify(c.oakInput))
	c.loadShallowFunc("print", c.oakPrint)
	c.LoadFunc("ls", c.callbackify(c.oakLs))
	c.LoadFunc("depOrder", c.oakDepOrder)
	// ___s_* — string-primitive natives (byte semantics, matching Oak's
	// byte-based len()). Oak libs dispatch via default(___s_x, ?) and fall
	// back to pure-Oak implementations when a host does not provide them:
	// the VM contract includes these, so every Go-hosted Magnolia has them
	// and every Oak lib stays portable.
	c.LoadFunc("___s_indexof", c.oakSNativeIndexOf)
	c.LoadFunc("___s_contains", c.oakSNativeContains)
	c.LoadFunc("___s_split", c.oakSNativeSplit)
	c.LoadFunc("___s_slice", c.oakSNativeSlice)
	c.LoadFunc("___s_replace", c.oakSNativeReplace)
	c.LoadFunc("___s_join", c.oakSNativeJoin)
	c.LoadFunc("___sort_by", c.oakSortBy)
	c.LoadFunc("___s_idents", c.oakSNativeIdents)
	// worker contexts (worker.go)
	c.loadWorkerBuiltins()
	c.LoadFunc("rm", c.callbackify(c.oakRm))
	c.LoadFunc("mkdir", c.callbackify(c.oakMkdir))
	c.LoadFunc("stat", c.callbackify(c.oakStat))
	c.LoadFunc("open", c.callbackify(c.oakOpen))
	c.LoadFunc("close", c.callbackify(c.oakClose))
	c.LoadFunc("read", c.callbackify(c.oakRead))
	c.LoadFunc("write", c.callbackify(c.oakWrite))
	c.LoadFunc("listen", c.oakListen)
	c.LoadFunc("req", c.callbackify(c.oakReq))
	c.LoadFunc("socket_connect", c.callbackify(c.oakSocketConnect))
	c.LoadFunc("socket_send", c.callbackify(c.oakSocketSend))
	c.LoadFunc("socket_recv", c.callbackify(c.oakSocketRecv))
	c.LoadFunc("socket_recv_exact", c.callbackify(c.oakSocketRecvExact))
	c.LoadFunc("socket_recv_line", c.callbackify(c.oakSocketRecvLine))
	c.LoadFunc("socket_starttls", c.callbackify(c.oakSocketStartTLS))
	c.LoadFunc("socket_close", c.callbackify(c.oakSocketClose))
	c.LoadFunc("socket_listen", c.oakSocketListen)
	c.LoadFunc("ws_dial", c.callbackify(c.oakWSDial))
	c.LoadFunc("ws_send", c.callbackify(c.oakWSSend))
	c.LoadFunc("ws_recv", c.callbackify(c.oakWSRecv))
	c.LoadFunc("ws_close", c.callbackify(c.oakWSClose))
	c.LoadFunc("ws_listen", c.oakWSListen)

	// math
	c.LoadFunc("sin", c.oakSin)
	c.LoadFunc("cos", c.oakCos)
	c.LoadFunc("tan", c.oakTan)
	c.LoadFunc("asin", c.oakAsin)
	c.LoadFunc("acos", c.oakAcos)
	c.LoadFunc("atan", c.oakAtan)
	c.LoadFunc("pow", c.oakPow)
	c.LoadFunc("log", c.oakLog)

	// language and runtime APIs
	c.LoadFunc("___runtime_lib", c.rtLib)
	// AST pass for the C codegen: wave C10 hoists capture-free named nested
	// functions to module scope before rendering (plan §19.23)
	c.LoadFunc("___c10_hoist", c.oakC10Hoist)
	c.LoadFunc("___runtime_lib?", c.rtIsLib)
	c.LoadFunc("___runtime_gc", c.rtGC)
	c.LoadFunc("___runtime_mem", c.rtMem)
	c.LoadFunc("___runtime_proc", c.rtProc)
	c.LoadFunc("___runtime_go_version", c.rtGoVersion)
	c.LoadFunc("___runtime_sys_info", c.rtSysInfo)
	c.LoadFunc("___runtime_realpath", c.rtRealpath)
	c.LoadFunc("___runtime_selfexe", c.rtSelfExe)
	c.LoadFunc("___runtime_move", c.rtMove)
	c.LoadFunc("___runtime_lstat", c.rtLstat)
	c.LoadFunc("___runtime_installer_add_path", c.rtInstallerAddPath)
	c.LoadFunc("___runtime_installer_self_base", c.rtInstallerSelfBase)
	c.LoadFunc("___runtime_installer_sha256", c.rtInstallerSHA256)
	c.LoadFunc("___runtime_restore_file", c.rtRestoreFile)
	c.LoadFunc("___runtime_chmod", c.rtChmod)
	c.LoadFunc("___runtime_tempdir", c.rtTempDir)
	c.LoadFunc("___runtime_sockets", c.rtSockets)
	c.LoadFunc("___runtime_close_all", c.rtCloseAll)
	c.LoadFunc("___runtime_chans", c.rtChans)
	c.LoadFunc("___runtime_drop_chans", c.rtDropChans)
	c.LoadFunc("___runtime_files", c.rtFiles)
	c.LoadFunc("___runtime_close_files", c.rtCloseFiles)

	// native Wasm engine host surface
	c.LoadFunc("___wasm_compile", c.oakWasmCompile)
	c.LoadFunc("___wasm_call", c.oakWasmCall)
	c.LoadFunc("___wasm_free", c.oakWasmFree)
	c.LoadFunc("___wasm_exports", c.oakWasmExports)
	c.LoadFunc("___wasm_state", c.oakWasmState)
	c.LoadFunc("___wasm_instantiate", c.oakWasmInstantiate)
	c.LoadFunc("___wasm_free_instance", c.oakWasmFreeInstance)
	c.LoadFunc("___wasm_mem_read", c.oakWasmMemRead)
	c.LoadFunc("___wasm_mem_write", c.oakWasmMemWrite)
	c.LoadFunc("___wasm_exports_detail", c.oakWasmExportsDetail)
	c.LoadFunc("___wasm_global_read", c.oakWasmGlobalRead)
	c.LoadFunc("___wasm_global_write", c.oakWasmGlobalWrite)
	c.LoadFunc("___wasm_table_read", c.oakWasmTableRead)
	c.LoadFunc("___wasm_table_write", c.oakWasmTableWrite)

	// execution mode switching
	c.LoadFunc("bytecode", c.oakBytecodeCall)
	c.LoadFunc("interpreter", c.oakInterpreterCall)
}

func errObj(message string) ObjectValue {
	return ObjectValue{
		"type":  AtomValue("error"),
		"error": MakeString(message),
		// typed-error kind (errors.oak hierarchy) as an ATOM so Oak-side
		// errors.is()/kind() match engine errors exactly like lib-made ones.
		"kind": AtomValue(classifyReason(message)),
	}
}

func syscallErrObj(message string) ObjectValue {
	return ObjectValue{
		"type":  AtomValue("error"),
		"error": MakeString(message),
		"kind":  AtomValue(classifyReason(message)),
		"errno": IntValue(0),
		"r1":    IntValue(0),
		"r2":    IntValue(0),
	}
}

var ()

type oakSocketConn struct {
	conn      net.Conn
	reader    *bufio.Reader
	isTLS     bool
	serverTLS bool
}

func chanSentObj() ObjectValue {
	return ObjectValue{
		"type": AtomValue("sent"),
	}
}

func chanDataObj(data Value) ObjectValue {
	return ObjectValue{
		"type": AtomValue("data"),
		"data": data,
	}
}

func websocketObj(id int64) ObjectValue {
	return ObjectValue{
		"type": AtomValue("websocket"),
		"id":   IntValue(id),
	}
}

func socketObj(id int64) ObjectValue {
	return ObjectValue{
		"type": AtomValue("socket"),
		"id":   IntValue(id),
	}
}

func websocketEvent(messageType int, data []byte) ObjectValue {
	return ObjectValue{
		"type":   AtomValue("message"),
		"opcode": IntValue(messageType),
		"data":   MakeString(string(data)),
	}
}

func websocketClosedEvent(code int, reason string) ObjectValue {
	return ObjectValue{
		"type":   AtomValue("closed"),
		"code":   IntValue(code),
		"reason": MakeString(reason),
	}
}

func socketClosedEvent() ObjectValue {
	return ObjectValue{
		"type": AtomValue("closed"),
	}
}

func socketDataEvent(data []byte) ObjectValue {
	return ObjectValue{
		"type": AtomValue("data"),
		"data": MakeString(string(data)),
	}
}

func makeHeaderObject(headers http.Header) ObjectValue {
	out := ObjectValue{}
	for key, values := range headers {
		out[key] = MakeString(strings.Join(values, ","))
	}
	return out
}

func (c *Context) getWebsocket(arg Value, fnName string) (*websocket.Conn, int64, *runtimeError) {
	wsObj, ok := arg.(ObjectValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a websocket, got %s", fnName, arg),
		}
	}

	typeVal, ok := wsObj["type"].(AtomValue)
	if !ok || typeVal != AtomValue("websocket") {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a websocket, got %s", fnName, arg),
		}
	}

	id, ok := wsObj["id"].(IntValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Websocket %s is malformed", arg),
		}
	}

	c.eng.netLock.Lock()
	conn, ok := c.eng.wsConns[int64(id)]
	c.eng.netLock.Unlock()
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Websocket %s is not available", arg),
		}
	}

	return conn, int64(id), nil
}

// storeWebsocket registers a live websocket with the engine and returns its
// stable handle object. State is engine-owned; nothing is global.
func (c *Context) storeWebsocket(conn *websocket.Conn) ObjectValue {
	c.eng.netLock.Lock()
	id := c.eng.nextWsID
	c.eng.nextWsID++
	c.eng.wsConns[id] = conn
	c.eng.netLock.Unlock()

	return websocketObj(id)
}

// storeSocket registers a live raw socket with the engine and returns its
// stable handle object.
func (c *Context) storeSocket(conn net.Conn, isTLS bool, serverTLS bool) ObjectValue {
	c.eng.netLock.Lock()
	id := c.eng.nextSockID
	c.eng.nextSockID++
	c.eng.socketConns[id] = &oakSocketConn{
		conn:      conn,
		reader:    bufio.NewReader(conn),
		isTLS:     isTLS,
		serverTLS: serverTLS,
	}
	c.eng.netLock.Unlock()

	return socketObj(id)
}

// removeSocket drops a raw socket from the engine registry. The handle becomes
// permanently invalid for every context sharing this engine.
func (c *Context) removeSocket(id int64) {
	c.eng.netLock.Lock()
	delete(c.eng.socketConns, id)
	c.eng.netLock.Unlock()
}

func (c *Context) getSocket(arg Value, fnName string) (*oakSocketConn, int64, *runtimeError) {
	socketValue, ok := arg.(ObjectValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a socket, got %s", fnName, arg),
		}
	}

	typeVal, ok := socketValue["type"].(AtomValue)
	if !ok || typeVal != AtomValue("socket") {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a socket, got %s", fnName, arg),
		}
	}

	id, ok := socketValue["id"].(IntValue)
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Socket %s is malformed", arg),
		}
	}

	c.eng.netLock.Lock()
	conn, ok := c.eng.socketConns[int64(id)]
	c.eng.netLock.Unlock()
	if !ok {
		return nil, 0, &runtimeError{
			reason: fmt.Sprintf("Socket %s is not available", arg),
		}
	}

	return conn, int64(id), nil
}

func (c *Context) removeWebsocket(id int64) {
	c.eng.netLock.Lock()
	delete(c.eng.wsConns, id)
	c.eng.netLock.Unlock()
}

func (c *Context) getGoChan(arg Value, fnName string) (chan Value, *runtimeError) {
	chObj, ok := arg.(ObjectValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a channel, got %s", fnName, arg),
		}
	}

	typeVal, ok := chObj["type"].(AtomValue)
	if !ok || typeVal != AtomValue("channel") {
		return nil, &runtimeError{
			reason: fmt.Sprintf("First argument to %s must be a channel, got %s", fnName, arg),
		}
	}

	id, ok := chObj["id"].(IntValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Channel %s is malformed", arg),
		}
	}

	c.eng.chanLock.Lock()
	ch, ok := c.eng.chanMap[int64(id)]
	c.eng.chanLock.Unlock()
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Channel %s is not available", arg),
		}
	}

	return ch, nil
}

func rawMemoryRegion(addr uintptr, length int) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(addr)), length)
}

func (c *Context) callbackify(syncFn builtinFn) builtinFn {
	return func(args []Value) (Value, *runtimeError) {
		if len(args) == 0 {
			return syncFn(args)
		}

		lastArg := args[len(args)-1]
		if !c.isCallableValue(lastArg) {
			return syncFn(args)
		}

		syncArgs := args[:len(args)-1]
		c.eng.Add(1)
		go func() {
			defer c.eng.Done()

			evt, err := syncFn(syncArgs)
			if err != nil {
				c.eng.reportErr(err)
				return
			}

			c.Lock()
			defer c.Unlock()
			_, err = c.EvalFnValueAsync(lastArg, false, evt)
			if err != nil {
				c.eng.reportErr(err)
				return
			}
		}()

		return null, nil
	}
}

// isCallableValue reports whether v can be invoked by evalFnCall.
func (c *Context) isCallableValue(v Value) bool {
	switch fn := v.(type) {
	case FnValue, BuiltinFnValue, ClassValue:
		return true
	case *closureVal:
		return fn.call != nil
	default:
		return false
	}
}

// isGoTargetValue reports whether v is a valid target for go().
// Builtins/classes are intentionally excluded to preserve existing behavior.
func (c *Context) isGoTargetValue(v Value) bool {
	switch fn := v.(type) {
	case FnValue:
		return true
	case *closureVal:
		return fn.call != nil
	default:
		return false
	}
}

func (c *Context) oakStdlibs(args []Value) (Value, *runtimeError) {
	if len(args) != 0 {
		return nil, &runtimeError{reason: "___stdlibs takes no arguments"}
	}

	obj := make(map[string]Value)
	for name, source := range allStdlibSources() {
		obj[name] = MakeString(source)
	}
	// Virtual consumes this inventory to resolve standard-library source.
	// Use the same snapshot precedence and aliases as normal imports.
	for path := range c.eng.snapshotFiles {
		if !strings.HasSuffix(path, ".oak") {
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(path, "lib/"), ".oak")
		if name == "" {
			continue
		}
		if source, ok := snapshotLibSourceFrom(c.eng.snapshotFiles, name); ok {
			obj[name] = MakeString(string(source))
		}
	}
	for alias := range stdlibAliases {
		if source, ok := snapshotLibSourceFrom(c.eng.snapshotFiles, alias); ok {
			obj[alias] = MakeString(string(source))
		}
	}
	return ObjectValue(obj), nil
}

func (c *Context) oakImport(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("import", args, 1); err != nil {
		return nil, err
	}

	pathBytes, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("path to import() must be a string, got %s", args[0]),
		}
	}
	pathStr := pathBytes.stringContent()

	// if a stdlib, just import the library from binary
	if isStdLib(pathStr) {
		return c.LoadLib(pathStr)
	}

	// Embedded sources (stdlib libs and CLI commands) reference each other
	// with './name.ext' relative paths that have no meaning on disk; map
	// them back onto the embedded library set so the bundled lib tree is
	// self-contained.
	if strings.HasPrefix(c.currentFile, "(") {
		base := strings.TrimPrefix(pathStr, "./")
		if ext := filepath.Ext(base); ext != "" {
			base = base[:len(base)-len(ext)]
		}
		if base != pathStr && isStdLib(base) {
			return c.LoadLib(base)
		}
	}

	supportedExts := []string{".oak", ".ok", ".mag", ".mg"}
	candidatePaths := make([]string, 0, len(supportedExts))
	inputExt := filepath.Ext(pathStr)
	if inputExt != "" {
		for _, ext := range supportedExts {
			if strings.EqualFold(inputExt, ext) {
				candidatePaths = append(candidatePaths, pathStr)
				break
			}
		}
	}
	if len(candidatePaths) == 0 {
		for _, ext := range supportedExts {
			candidatePaths = append(candidatePaths, pathStr+ext)
		}
	}

	var (
		file     *os.File
		source   io.Reader
		err      error
		filePath string
	)
	for _, candidate := range candidatePaths {
		resolved := candidate
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(c.rootPath, resolved)
		}
		resolved = filepath.Clean(resolved)
		if !filepath.IsAbs(resolved) {
			if absPath, absErr := filepath.Abs(resolved); absErr == nil {
				resolved = absPath
			}
		}

		if c.eng.packedRoot != "" {
			// An embedded-source pack must never import an unpinned host file,
			// even when the host happens to have a matching relative path.
			rel, relErr := filepath.Rel(c.eng.packedRoot, resolved)
			if relErr == nil && rel != ".." &&
				!strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				if data, exists := c.eng.packedFiles[filepath.ToSlash(rel)]; exists {
					source = bytes.NewReader(data)
					filePath = resolved
					break
				}
			}
			continue
		}
		file, err = os.Open(resolved)
		if err == nil {
			source = file
			filePath = resolved
			break
		}
	}
	if source == nil {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Could not open %s (%s)", pathStr, strings.Join(supportedExts, ", ")),
		}
	}
	if file != nil {
		defer file.Close()
	}

	c.eng.importLock.RLock()
	imported, ok := c.eng.importMap[filePath]
	c.eng.importLock.RUnlock()
	if ok {
		return ObjectValue(imported.vars), nil
	}

	ctx := c.ChildContext(filepath.Dir(filePath))
	ctx.currentFile = filePath
	c.eng.importLock.Lock()
	c.eng.importMap[filePath] = ctx.scope
	c.eng.importLock.Unlock()
	ctx.LoadBuiltins()

	ctx.Unlock()
	_, err = ctx.Eval(source)
	ctx.Lock()
	if err != nil {
		if runtimeErr, ok := err.(*runtimeError); ok {
			return nil, runtimeErr
		} else {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Error importing %s: %s", pathStr, err.Error()),
			}
		}
	}

	return ObjectValue(ctx.scope.vars), nil
}

func (c *Context) oakInt(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("int", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case IntValue:
		return arg, nil
	case PointerValue:
		return IntValue(arg), nil
	case FloatValue:
		return IntValue(math.Floor(float64(arg))), nil
	case *StringValue:
		n, err := strconv.ParseInt(arg.stringContent(), 10, 64)
		if err != nil {
			return null, nil
		}
		return IntValue(n), nil
	default:
		return null, nil
	}
}

func (c *Context) oakFloat(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("float", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case IntValue:
		return FloatValue(arg), nil
	case FloatValue:
		return arg, nil
	case *StringValue:
		f, err := strconv.ParseFloat(arg.stringContent(), 64)
		if err != nil {
			return null, nil
		}
		return FloatValue(f), nil
	default:
		return null, nil
	}
}

func (c *Context) oakAtom(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("atom", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		return AtomValue(arg.stringContent()), nil
	case AtomValue:
		return arg, nil
	default:
		return AtomValue(arg.String()), nil
	}
}

func (c *Context) oakString(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("string", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		return arg, nil
	case AtomValue:
		return MakeString(string(arg)), nil
	default:
		return MakeString(arg.String()), nil
	}
}

func (c *Context) oakCodepoint(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("codepoint", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		if len(*arg) != 1 {
			return null, nil
		}
		return IntValue(int64((*arg)[0])), nil
	default:
		return null, nil
	}
}

func (c *Context) oakChar(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("char", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case IntValue:
		codepoint := int64(arg)
		if codepoint < 0 {
			codepoint = 0
		}
		if codepoint > 255 {
			codepoint = 255
		}
		return MakeSingleByteString(byte(codepoint)), nil
	default:
		return null, nil
	}
}

func (c *Context) oakType(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("type", args, 1); err != nil {
		return nil, err
	}

	switch args[0].(type) {
	case NullValue:
		return AtomValue("null"), nil
	case EmptyValue:
		return AtomValue("empty"), nil
	case IntValue:
		return AtomValue("int"), nil
	case FloatValue:
		return AtomValue("float"), nil
	case BoolValue:
		return AtomValue("bool"), nil
	case AtomValue:
		return AtomValue("atom"), nil
	case *StringValue:
		return AtomValue("string"), nil
	case *ListValue:
		return AtomValue("list"), nil
	case ObjectValue:
		return AtomValue("object"), nil
	case FnValue, BuiltinFnValue, ClassValue, *closureVal:
		return AtomValue("function"), nil
	case PointerValue:
		return AtomValue("pointer"), nil
	case BufValue:
		// buf(n) values reached the panic below: type(buf(4)) killed the
		// whole process instead of reporting :buf
		return AtomValue("buf"), nil
	}

	panic("Unreachable: unknown runtime value")
}

func (c *Context) oakName(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("name", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case AtomValue:
		return arg, nil
	case *StringValue:
		return AtomValue(arg.stringContent()), nil
	case ClassValue:
		return AtomValue(arg.defn.name), nil
	case FnValue:
		return AtomValue(arg.defn.name), nil
	case BuiltinFnValue:
		return AtomValue(arg.name), nil
	case PointerValue:
		c.eng.nameRefLock.Lock()
		nameVal, ok := c.eng.nameRefs[uintptr(arg)]
		c.eng.nameRefLock.Unlock()
		if ok {
			return AtomValue(nameVal.stringContent()), nil
		}
	}

	return AtomValue(args[0].String()), nil
}

func (c *Context) oakClassMatch(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("csof", args, 1); err != nil {
		return nil, err
	}

	if len(args) == 1 {
		_, ok := args[0].(ClassValue)
		return BoolValue(ok), nil
	}

	leftClass, leftIsClass := args[0].(ClassValue)
	rightClass, rightIsClass := args[1].(ClassValue)
	leftAtom, leftIsAtom := args[0].(AtomValue)
	rightAtom, rightIsAtom := args[1].(AtomValue)

	switch {
	case leftIsClass && rightIsClass:
		return BoolValue(leftClass.Eq(rightClass)), nil
	case leftIsClass && rightIsAtom:
		return BoolValue(leftClass.defn.name == string(rightAtom)), nil
	case leftIsAtom && rightIsClass:
		return BoolValue(string(leftAtom) == rightClass.defn.name), nil
	default:
		return BoolValue(false), nil
	}
}

func (c *Context) oakLen(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("string", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		return IntValue(len(*arg)), nil
	case *ListValue:
		return IntValue(len(*arg)), nil
	case ObjectValue:
		return IntValue(len(arg)), nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("%s does not support a len() call", arg),
		}
	}
}

func makeIntListUpTo(max int) Value {
	list := make(ListValue, max)
	for i := 0; i < max; i++ {
		list[i] = IntValue(i)
	}
	return &list
}

func (c *Context) oakKeys(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("keys", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		return makeIntListUpTo(len(*arg)), nil
	case *ListValue:
		return makeIntListUpTo(len(*arg)), nil
	case ObjectValue:
		keys := make(ListValue, 0, len(arg))
		for key := range arg {
			keys = append(keys, MakeString(key))
		}
		return &keys, nil
	default:
		return MakeList(), nil
	}
}

func (c *Context) oakArgs(_ []Value) (Value, *runtimeError) {
	goArgs := os.Args
	if c.eng.argsOverride != nil {
		goArgs = c.eng.argsOverride
	}
	args := make(ListValue, len(goArgs))
	for i, arg := range goArgs {
		args[i] = MakeString(arg)
	}
	return &args, nil
}

func (c *Context) oakEnv(_ []Value) (Value, *runtimeError) {
	envVars := ObjectValue{}
	for _, e := range os.Environ() {
		kv := strings.SplitN(e, "=", 2)
		envVars[kv[0]] = MakeString(kv[1])
	}
	return envVars, nil
}

func (c *Context) oakTime(_ []Value) (Value, *runtimeError) {
	unixSeconds := float64(time.Now().UnixNano()) / 1e9
	return FloatValue(unixSeconds), nil
}

func (c *Context) oakNanotime(_ []Value) (Value, *runtimeError) {
	return IntValue(time.Now().UnixNano()), nil
}

func (c *Context) oakRand(_ []Value) (Value, *runtimeError) {
	return FloatValue(rand.Float64()), nil
}

func (c *Context) oakSrand(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("srand", args, 1); err != nil {
		return nil, err
	}

	bufLen, ok1 := args[0].(IntValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call srand(%s)", args[0]),
		}
	}

	buf := make([]byte, bufLen)
	_, err := crand.Read(buf)
	if err != nil {
		return null, nil
	}

	bytes := StringValue(buf)
	return &bytes, nil
}

func (c *Context) oakWait(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("wait", args, 1); err != nil {
		return nil, err
	}

	// in both Oak & Go, duration <= 0 results in immediate completion
	switch arg := args[0].(type) {
	case IntValue:
		time.Sleep(time.Duration(float64(arg) * float64(time.Second)))
	case FloatValue:
		time.Sleep(time.Duration(float64(arg) * float64(time.Second)))
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call wait(%s)", args[0]),
		}
	}

	return null, nil
}

func (c *Context) oakExit(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("exit", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case IntValue:
		os.Exit(int(arg))
		// unreachable
		return null, nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call exit(%s)", args[0]),
		}
	}
}

func (c *Context) oakExec(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("exec", args, 3); err != nil {
		return nil, err
	}

	path, ok1 := args[0].(*StringValue)
	cliArgs, ok2 := args[1].(*ListValue)
	stdin, ok3 := args[2].(*StringValue)
	if !ok1 || !ok2 || !ok3 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call exec(%s, %s, %s)", args[0], args[1], args[2]),
		}
	}

	argsList := make([]string, len(*cliArgs))
	for i, arg := range *cliArgs {
		if argStr, ok := arg.(*StringValue); ok {
			argsList[i] = argStr.stringContent()
		} else {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Mismatched types in call exec, arguments must be strings in %s", cliArgs),
			}
		}
	}

	cmd := exec.Command(path.stringContent(), argsList...)
	stdoutBuf := bytes.Buffer{}
	stderrBuf := bytes.Buffer{}
	cmd.Stdin = strings.NewReader(stdin.stringContent())
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	err := cmd.Start()
	if err != nil {
		return errObj(fmt.Sprintf("Could not start command in exec(): %s", err.Error())), nil
	}

	err = cmd.Wait()
	exitCode := 0
	if err != nil {
		// if there is an err but err is just ExitErr, this means the process
		// ran successfully but exited with an error code. We consider this ok
		// and keep going.
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			}
		}
	}

	stdout, err := io.ReadAll(&stdoutBuf)
	if err != nil {
		return errObj(fmt.Sprintf("Could not read stdout from exec(): %s", err.Error())), nil
	}
	stdoutVal := StringValue(stdout)
	stderr, err := io.ReadAll(&stderrBuf)
	if err != nil {
		return errObj(fmt.Sprintf("Could not read stderr from exec(): %s", err.Error())), nil
	}
	stderrVal := StringValue(stderr)

	return ObjectValue{
		"type":   AtomValue("end"),
		"status": IntValue(exitCode),
		"stdout": &stdoutVal,
		"stderr": &stderrVal,
	}, nil
}

func (c *Context) oakSysProc(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("sysproc", args, 2); err != nil {
		return nil, err
	}

	library, ok1 := args[0].(*StringValue)
	name, ok2 := args[1].(*StringValue)
	if !ok1 || !ok2 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call sysproc(%s, %s)", args[0], args[1]),
		}
	}

	addr, err := lookupSysProc(library.stringContent(), name.stringContent())
	if err != nil {
		return errObj(fmt.Sprintf("Could not resolve procedure %s!%s: %s",
			library.stringContent(), name.stringContent(), err.Error())), nil
	}

	return ObjectValue{
		"type":    AtomValue("proc"),
		"library": MakeString(library.stringContent()),
		"name":    MakeString(name.stringContent()),
		"addr":    IntValue(addr),
	}, nil
}

func (c *Context) oakUTF16(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("utf16", args, 1); err != nil {
		return nil, err
	}

	arg, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call utf16(%s)", args[0]),
		}
	}

	encoded := utf16pkg.Encode([]rune(arg.stringContent()))
	buf := make([]byte, 0, (len(encoded)+1)*2)
	for _, word := range encoded {
		buf = append(buf, byte(word), byte(word>>8))
	}
	buf = append(buf, 0, 0)

	val := StringValue(buf)
	return &val, nil
}

func (c *Context) oakBits(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("bits", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *ListValue:
		buf := make([]byte, len(*arg))
		for i, val := range *arg {
			intVal, ok := val.(IntValue)
			if !ok || intVal < 0 || intVal > 255 {
				return nil, &runtimeError{
					reason: fmt.Sprintf("bits(list) expects byte values 0-255, got %s", val),
				}
			}
			buf[i] = byte(intVal)
		}
		bitsVal := StringValue(buf)
		return &bitsVal, nil
	case *StringValue:
		bytes := make(ListValue, len(*arg))
		for i, b := range *arg {
			bytes[i] = IntValue(b)
		}
		return &bytes, nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("bits() expects a list of bytes or a byte string, got %s", args[0]),
		}
	}
}

// oakPointer converts its argument to a pointer value.  It accepts an
// integer or a byte string; the latter behaves exactly like addr(), returning
// a pointer to the first element. Passing a pointer already returns it
// unchanged. The function exists purely to make pointer conversions explicit
// rather than relying on implicit casting from integers.
func (c *Context) oakPointer(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("pointer", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case IntValue:
		if arg < 0 {
			return nil, &runtimeError{
				reason: fmt.Sprintf("pointer() expects a non-negative integer, got %d", arg),
			}
		}
		return PointerValue(uintptr(arg)), nil
	case *StringValue:
		if len(*arg) == 0 {
			return PointerValue(0), nil
		}
		return PointerValue(uintptr(unsafe.Pointer(&(*arg)[0]))), nil
	case AtomValue:
		if arg == "" {
			return PointerValue(0), nil
		}

		atomName := string(arg)
		c.eng.nameRefLock.Lock()
		if ptr, ok := c.eng.namePtrs[atomName]; ok {
			c.eng.nameRefLock.Unlock()
			return PointerValue(ptr), nil
		}

		buf := StringValue([]byte(atomName))
		ptr := uintptr(unsafe.Pointer(&buf[0]))
		if c.eng.nameRefs == nil {
			c.eng.nameRefs = map[uintptr]*StringValue{}
		}
		if c.eng.namePtrs == nil {
			c.eng.namePtrs = map[string]uintptr{}
		}
		c.eng.nameRefs[ptr] = &buf
		c.eng.namePtrs[atomName] = ptr
		c.eng.nameRefLock.Unlock()

		return PointerValue(ptr), nil
	case PointerValue:
		return arg, nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("pointer() expects int, atom, or byte string, got %s", args[0]),
		}
	}
}

func (c *Context) memWriteBytes(val Value) (*StringValue, *runtimeError) {
	switch data := val.(type) {
	case *StringValue:
		return data, nil
	case AtomValue:
		s := StringValue([]byte(string(data)))
		return &s, nil
	case *ListValue:
		buf := make([]byte, len(*data))
		for i, el := range *data {
			byteVal, ok := el.(IntValue)
			if !ok || byteVal < 0 || byteVal > 255 {
				return nil, &runtimeError{reason: fmt.Sprintf("memwrite list payload expects byte values 0-255, got %s", el)}
			}
			buf[i] = byte(byteVal)
		}
		s := StringValue(buf)
		return &s, nil
	default:
		return nil, &runtimeError{reason: fmt.Sprintf("memwrite payload must be byte string, atom, or byte list, got %s", val)}
	}
}

func (c *Context) setNameRef(name AtomValue, data *StringValue) PointerValue {
	nameKey := string(name)
	if nameKey == "" {
		return PointerValue(0)
	}
	if len(*data) == 0 {
		c.eng.nameRefLock.Lock()
		if oldPtr, ok := c.eng.namePtrs[nameKey]; ok {
			delete(c.eng.nameRefs, oldPtr)
			delete(c.eng.namePtrs, nameKey)
		}
		c.eng.nameRefLock.Unlock()
		return PointerValue(0)
	}

	buf := StringValue(append([]byte(nil), (*data)...))
	ptr := uintptr(unsafe.Pointer(&buf[0]))

	c.eng.nameRefLock.Lock()
	if c.eng.nameRefs == nil {
		c.eng.nameRefs = map[uintptr]*StringValue{}
	}
	if c.eng.namePtrs == nil {
		c.eng.namePtrs = map[string]uintptr{}
	}
	if oldPtr, ok := c.eng.namePtrs[nameKey]; ok {
		delete(c.eng.nameRefs, oldPtr)
	}
	c.eng.nameRefs[ptr] = &buf
	c.eng.namePtrs[nameKey] = ptr
	c.eng.nameRefLock.Unlock()

	return PointerValue(ptr)
}

func (c *Context) oakAddr(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("addr", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		if len(*arg) == 0 {
			return PointerValue(0), nil
		}
		return PointerValue(uintptr(unsafe.Pointer(&(*arg)[0]))), nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("addr() expects a byte string, got %s", args[0]),
		}
	}
}

// oakBuf — allocate a zeroed managed byte buffer: buf(n) -> BufValue of
// n bytes. The safe allocation primitive for the mem*/pointer layer.
func (c *Context) oakBuf(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("buf", args, 1); err != nil {
		return nil, err
	}
	n, ok := args[0].(IntValue)
	if !ok || n < 0 {
		return nil, &runtimeError{reason: fmt.Sprintf("buf size must be a non-negative int, got %s", args[0])}
	}
	return BufValue{Data: make([]byte, n)}, nil
}

// oakBufGet — bufget(b, i) -> byte at index i as an int (0-255).
func (c *Context) oakBufGet(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("bufget", args, 2); err != nil {
		return nil, err
	}
	buf, ok := args[0].(BufValue)
	if !ok {
		return nil, &runtimeError{reason: "bufget argument 1 must be a buf"}
	}
	i, ok := args[1].(IntValue)
	if !ok {
		return nil, &runtimeError{reason: "bufget index must be an int"}
	}
	if i < 0 || int(i) >= len(buf.Data) {
		return nil, &runtimeError{reason: fmt.Sprintf("bufget index %d out of range (len %d)", i, len(buf.Data))}
	}
	return IntValue(buf.Data[i]), nil
}

// oakBufSet — bufset(b, i, v) writes byte v (0-255) at index i; returns b
// so bufset can compose in pipes.
func (c *Context) oakBufSet(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("bufset", args, 3); err != nil {
		return nil, err
	}
	buf, ok := args[0].(BufValue)
	if !ok {
		return nil, &runtimeError{reason: "bufset argument 1 must be a buf"}
	}
	i, ok := args[1].(IntValue)
	if !ok {
		return nil, &runtimeError{reason: "bufset index must be an int"}
	}
	v, ok := args[2].(IntValue)
	if !ok {
		return nil, &runtimeError{reason: "bufset value must be an int"}
	}
	if i < 0 || int(i) >= len(buf.Data) {
		return nil, &runtimeError{reason: fmt.Sprintf("bufset index %d out of range (len %d)", i, len(buf.Data))}
	}
	buf.Data[i] = byte(v % 256)
	return buf, nil
}

// oakBufLen — buflen(b) -> number of bytes.
func (c *Context) oakBufLen(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("buflen", args, 1); err != nil {
		return nil, err
	}
	buf, ok := args[0].(BufValue)
	if !ok {
		return nil, &runtimeError{reason: "buflen argument must be a buf"}
	}
	return IntValue(len(buf.Data)), nil
}

func (c *Context) oakMemRead(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("memread", args, 2); err != nil {
		return nil, err
	}

	// memread now accepts either an integer or pointer as its first argument.
	addrVal := args[0]
	length, ok2 := args[1].(IntValue)
	if !ok2 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call memread(%s, %s)", args[0], args[1]),
		}
	}
	var addr uintptr
	switch v := addrVal.(type) {
	case IntValue:
		if v < 0 {
			return nil, &runtimeError{
				reason: fmt.Sprintf("memread address must be non-negative, got %d", v),
			}
		}
		addr = uintptr(v)
	case PointerValue:
		addr = uintptr(v)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("memread address must be int or pointer, got %s", addrVal),
		}
	}
	if length < 0 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("memread length must be non-negative, got %d", length),
		}
	}
	if length == 0 {
		return MakeString(""), nil
	}
	if addr == 0 {
		return nil, &runtimeError{
			reason: "memread cannot read from null address",
		}
	}

	region := rawMemoryRegion(uintptr(addr), int(length))
	buf := append([]byte(nil), region...)
	value := StringValue(buf)
	return &value, nil
}

func (c *Context) oakMemWrite(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("memwrite", args, 2); err != nil {
		return nil, err
	}

	addrVal := args[0]
	data, dataErr := c.memWriteBytes(args[1])
	if dataErr != nil {
		return nil, dataErr
	}
	var addr uintptr
	switch v := addrVal.(type) {
	case IntValue:
		if v < 0 {
			return nil, &runtimeError{
				reason: fmt.Sprintf("memwrite address must be non-negative, got %d", v),
			}
		}
		addr = uintptr(v)
	case PointerValue:
		addr = uintptr(v)
	case AtomValue:
		ptr := c.setNameRef(v, data)
		if ptr == 0 {
			return IntValue(0), nil
		}
		return IntValue(len(*data)), nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("memwrite address must be int, pointer, or atom reference, got %s", addrVal),
		}
	}
	if len(*data) == 0 {
		return IntValue(0), nil
	}
	if addr == 0 {
		return nil, &runtimeError{
			reason: "memwrite cannot write to null address",
		}
	}

	region := rawMemoryRegion(addr, len(*data))
	return IntValue(copy(region, *data)), nil
}

func (c *Context) oakSyscall(args []Value) (Value, *runtimeError) {
	if len(args) < 1 {
		return syscallErrObj("syscall requires at least 1 argument (procedure or address)"), nil
	}

	var syscallTarget uintptr
	switch target := args[0].(type) {
	case IntValue:
		if target <= 0 {
			return syscallErrObj("invalid syscall target"), nil
		}
		syscallTarget = uintptr(target)
	case ObjectValue:
		if typeVal, ok := target["type"].(AtomValue); ok && typeVal == AtomValue("error") {
			return target, nil
		}

		typeVal, ok := target["type"].(AtomValue)
		if !ok || typeVal != AtomValue("proc") {
			return syscallErrObj(fmt.Sprintf("syscall target must be an integer or proc, got %s", args[0])), nil
		}

		addr, ok := target["addr"].(IntValue)
		if !ok || addr <= 0 {
			return syscallErrObj("invalid syscall target"), nil
		}
		syscallTarget = uintptr(addr)
	default:
		return syscallErrObj(fmt.Sprintf("syscall target must be an integer or proc, got %s", args[0])), nil
	}

	var syscallArgs []uintptr
	for i := 1; i < len(args); i++ {
		switch arg := args[i].(type) {
		case IntValue:
			syscallArgs = append(syscallArgs, uintptr(arg))
		case PointerValue:
			syscallArgs = append(syscallArgs, uintptr(arg))
		case BoolValue:
			if arg {
				syscallArgs = append(syscallArgs, 1)
			} else {
				syscallArgs = append(syscallArgs, 0)
			}
		case NullValue:
			syscallArgs = append(syscallArgs, 0)
		case *StringValue:
			if len(*arg) == 0 {
				syscallArgs = append(syscallArgs, 0)
				continue
			}
			syscallArgs = append(syscallArgs, uintptr(unsafe.Pointer(&(*arg)[0])))
		default:
			return syscallErrObj(fmt.Sprintf(
				"syscall argument %d must be int, pointer, bool, string, or ?, got %s", i, arg,
			)), nil
		}
	}

	r1, r2, err := oakSyscallN(syscallTarget, syscallArgs...)
	runtime.KeepAlive(args)

	if err != 0 {
		return ObjectValue{
			"type":  AtomValue("error"),
			"error": MakeString(err.Error()),
			"kind":  AtomValue(classifyReason(err.Error())),
			"errno": IntValue(err),
			"r1":    IntValue(r1),
			"r2":    IntValue(r2),
		}, nil
	}

	return ObjectValue{
		"type":  AtomValue("success"),
		"errno": IntValue(0),
		"r1":    IntValue(r1),
		"r2":    IntValue(r2),
	}, nil
}

func (c *Context) oakWinMsgLoop(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("win_msg_loop", args, 1); err != nil {
		return nil, err
	}

	if runtime.GOOS != "windows" {
		return errObj("win_msg_loop is only supported on Windows"), nil
	}

	var hwnd uintptr
	switch v := args[0].(type) {
	case IntValue:
		if v < 0 {
			return nil, &runtimeError{reason: fmt.Sprintf("win_msg_loop expects a non-negative handle, got %d", v)}
		}
		hwnd = uintptr(v)
	case PointerValue:
		hwnd = uintptr(v)
	default:
		return nil, &runtimeError{reason: fmt.Sprintf("win_msg_loop expects int or pointer, got %s", args[0])}
	}

	getMessageAddr, err := lookupSysProc("user32.dll", "GetMessageW")
	if err != nil {
		return errObj("Could not resolve user32.dll!GetMessageW: " + err.Error()), nil
	}
	translateMessageAddr, err := lookupSysProc("user32.dll", "TranslateMessage")
	if err != nil {
		return errObj("Could not resolve user32.dll!TranslateMessage: " + err.Error()), nil
	}
	dispatchMessageAddr, err := lookupSysProc("user32.dll", "DispatchMessageW")
	if err != nil {
		return errObj("Could not resolve user32.dll!DispatchMessageW: " + err.Error()), nil
	}
	isWindowAddr, err := lookupSysProc("user32.dll", "IsWindow")
	if err != nil {
		return errObj("Could not resolve user32.dll!IsWindow: " + err.Error()), nil
	}

	msgBuf := make([]byte, 48)
	msgPtr := uintptr(unsafe.Pointer(&msgBuf[0]))

	for {
		alive, _, _ := oakSyscallN(isWindowAddr, hwnd)
		if alive == 0 {
			return IntValue(0), nil
		}

		r1, _, callErr := oakSyscallN(getMessageAddr, msgPtr, 0, 0, 0)
		if int32(r1) == -1 {
			return ObjectValue{
				"type":  AtomValue("error"),
				"error": MakeString(callErr.Error()),
				"kind":  AtomValue(classifyReason(callErr.Error())),
				"errno": IntValue(callErr),
				"r1":    IntValue(r1),
				"r2":    IntValue(0),
			}, nil
		}
		if r1 == 0 {
			return IntValue(0), nil
		}

		oakSyscallN(translateMessageAddr, msgPtr)
		oakSyscallN(dispatchMessageAddr, msgPtr)
	}
}

func (c *Context) oakGo(args []Value) (Value, *runtimeError) {
	// From this point the engine may run Oak code concurrently: flip the
	// global lock gate before the spawned goroutine can observe it
	// (M1 TODO-06, §7.3). Monotonic - never flips back to false.
	engConcurrent.Store(true)
	if len(args) < 1 {
		return nil, &runtimeError{
			reason: "go requires at least 1 argument (function to run)",
		}
	}

	fn := args[0]
	if !c.isGoTargetValue(fn) {
		return nil, &runtimeError{
			reason: fmt.Sprintf("go argument must be a function, got %s", fn),
		}
	}

	fnArgs := args[1:] // remaining arguments

	// Fork a lightweight context so this goroutine can evaluate code in
	// parallel with other goroutines.  The forked context shares the engine
	// (channels, imports, WaitGroup) but runs evaluations without competing
	// for asyncEvalLock.  Scope variable reads are safe (per-scope RWMutex);
	// local bindings created during evaluation stay isolated in new child
	// scopes.
	fork := c.forkContext()

	// Mark the engine as concurrent so that new scopes allocate mutexes.
	c.eng.concurrent = true

	// Bounded fan-out: inline execution when too many spawned goroutines
	// are already live (see engine.liveGoroutines).
	if c.eng.liveGoroutines.Load() >= maxLiveGoroutines {
		_, err := fork.EvalFnValueParallel(fn, false, fnArgs...)
		if err != nil {
			c.eng.reportErr(err)
		}
		return null, nil
	}
	c.eng.liveGoroutines.Add(1)
	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		defer c.eng.liveGoroutines.Add(-1)
		_, err := fork.EvalFnValueParallel(fn, false, fnArgs...)
		if err != nil {
			c.eng.reportErr(err)
		}
	}()

	return null, nil
}

// oakGoFuture — goroutine-spawn primitive that ALWAYS delivers to the
// result channel: Oak's `go(fn)` runs the fn via a callback chain, and a
// runtime error inside that chain aborts evaluation before the Oak-side
// chan_send runs — leaving Future.get() blocked on chan_recv forever (the
// CLI worker-future hangs). go_future evaluates the fn directly and sends
// {type: :success|:error, value|error} on the channel in EVERY case.
func (c *Context) oakGoFuture(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("go_future", args, 2); err != nil {
		return nil, err
	}
	fn := args[0]
	if !c.isGoTargetValue(fn) {
		return nil, &runtimeError{reason: "go_future argument 1 must be a function"}
	}
	engConcurrent.Store(true)
	fork := c.forkContext()
	c.eng.concurrent = true
	goCh, gerr := fork.getGoChan(args[1], "go_future")
	if gerr != nil {
		return nil, gerr
	}
	inline := c.eng.liveGoroutines.Load() >= maxLiveGoroutines
	deliver := func(val Value, err *runtimeError) {
		if err != nil {
			c.eng.reportErr(err)
			goCh <- ObjectValue{
				"type":  AtomValue("error"),
				"error": MakeString(err.Error()),
				"kind":  AtomValue(classifyReason(err.Error())),
			}
			return
		}
		goCh <- ObjectValue{
			"type":  AtomValue("success"),
			"value": val,
		}
	}
	if inline {
		// saturated: run synchronously, still deliver to the channel
		val, err := fork.EvalFnValueParallel(fn, false)
		deliver(val, err)
		return null, nil
	}
	c.eng.liveGoroutines.Add(1)
	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		defer c.eng.liveGoroutines.Add(-1)
		val, err := fork.EvalFnValueParallel(fn, false)
		fork.Unlock()
		deliver(val, err)
	}()
	return null, nil
}

func (c *Context) oakLockThread(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("lock_thread", args, 0); err != nil {
		return nil, err
	}
	runtime.LockOSThread()
	return null, nil
}

func (c *Context) oakUnlockThread(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("unlock_thread", args, 0); err != nil {
		return nil, err
	}
	runtime.UnlockOSThread()
	return null, nil
}

func (c *Context) oakMakeChan(args []Value) (Value, *runtimeError) {
	if len(args) > 1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("make_chan takes at most 1 argument, got %d", len(args)),
		}
	}

	bufSize := IntValue(0)
	if len(args) == 1 {
		sizeArg, ok := args[0].(IntValue)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Mismatched types in call make_chan(%s)", args[0]),
			}
		}
		if sizeArg < 0 {
			return nil, &runtimeError{
				reason: fmt.Sprintf("make_chan capacity must be non-negative, got %d", sizeArg),
			}
		}
		bufSize = sizeArg
	}

	c.eng.chanLock.Lock()
	id := c.eng.nextChanID
	c.eng.nextChanID++
	c.eng.chanMap[id] = make(chan Value, int(bufSize))
	c.eng.chanLock.Unlock()

	return ObjectValue{
		"type": AtomValue("channel"),
		"id":   IntValue(id),
		"cap":  bufSize,
	}, nil
}

func (c *Context) oakChanSend(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("chan_send", args, 2); err != nil {
		return nil, err
	}

	ch, err := c.getGoChan(args[0], "chan_send")
	if err != nil {
		return nil, err
	}

	value := args[1]
	if len(args) == 2 {
		c.Unlock()
		ch <- value
		c.Lock()
		return chanSentObj(), nil
	}

	if len(args) != 3 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("chan_send takes 2 arguments plus an optional callback, got %d", len(args)),
		}
	}

	callback := args[2]
	if !c.isCallableValue(callback) {
		return nil, &runtimeError{
			reason: fmt.Sprintf("chan_send callback must be a function, got %s", args[2]),
		}
	}

	c.eng.Go(func() {
		ch <- value

		c.Lock()
		defer c.Unlock()
		_, err := c.EvalFnValueAsync(callback, false, chanSentObj())
		if err != nil {
			c.eng.reportErr(err)
		}
	})

	return null, nil
}

func (c *Context) oakChanRecv(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("chan_recv", args, 1); err != nil {
		return nil, err
	}

	ch, err := c.getGoChan(args[0], "chan_recv")
	if err != nil {
		return nil, err
	}

	if len(args) == 1 {
		c.Unlock()
		value := <-ch
		c.Lock()
		return chanDataObj(value), nil
	}

	if len(args) != 2 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("chan_recv takes 1 argument plus an optional callback, got %d", len(args)),
		}
	}

	callback := args[1]
	if !c.isCallableValue(callback) {
		return nil, &runtimeError{
			reason: fmt.Sprintf("chan_recv callback must be a function, got %s", args[1]),
		}
	}

	c.eng.Add(1)
	go func() {
		defer c.eng.Done()
		value := <-ch

		c.Lock()
		defer c.Unlock()
		_, err := c.EvalFnValueAsync(callback, false, chanDataObj(value))
		if err != nil {
			c.eng.reportErr(err)
		}
	}()

	return null, nil
}

func (c *Context) oakChanTryRecv(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("chan_try_recv", args, 1); err != nil {
		return nil, err
	}

	ch, err := c.getGoChan(args[0], "chan_try_recv")
	if err != nil {
		return nil, err
	}

	select {
	case value := <-ch:
		return ObjectValue{
			"ok":   oakTrue,
			"data": value,
		}, nil
	default:
		return ObjectValue{
			"ok": oakFalse,
		}, nil
	}
}

// chan_try_send(ch, value) delivers value only if that would not block,
// returning {ok: true} on delivery and {ok: false} when the channel is full.
func (c *Context) oakChanTrySend(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("chan_try_send", args, 2); err != nil {
		return nil, err
	}

	ch, err := c.getGoChan(args[0], "chan_try_send")
	if err != nil {
		return nil, err
	}

	select {
	case ch <- args[1]:
		return ObjectValue{"ok": oakTrue}, nil
	default:
		return ObjectValue{"ok": oakFalse}, nil
	}
}

// ___class_make(name, ctor, statics) backs the bytecode engine's class
// lowering: it returns a real ClassValue (so static access, equality and
// type() match the tree-walker) whose constructor forwards to the compiled
// ctor fn. statics, when not ?, is called with the class and returns the
// static members (the engine's staticScope snapshot).
func (c *Context) oakClassMake(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___class_make", args, 3); err != nil {
		return nil, err
	}
	name, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: "___class_make name must be a string"}
	}
	tok := &token{}
	sc := newScope(nil)
	sc.put("__mg_ctor", args[1])
	class := ClassValue{
		defn: &classNode{
			name:    string(*name),
			restArg: "__mg_args",
			body: fnCallNode{
				fn:      identifierNode{payload: "__mg_ctor", tok: tok},
				restArg: identifierNode{payload: "__mg_args", tok: tok},
				tok:     tok,
			},
			tok: tok,
		},
		scope:  sc,
		static: ObjectValue{},
	}
	if cl, ok := args[1].(*closureVal); ok {
		class.vmCtor = cl
	}
	if _, isNull := args[2].(NullValue); !isNull {
		members, err := c.evalFnCall(args[2], false, []Value{class})
		if err != nil {
			return nil, err
		}
		if obj, ok := members.(ObjectValue); ok {
			for k, v := range obj {
				if k != string(*name) {
					class.static[k] = v
				}
			}
		}
	}
	return class, nil
}

// ___class_build(parents, args, rest, body) constructs an inheriting
// instance like constructClassValue: parents (objects, or classes/fns
// called with the constructor's arguments) merge in order, then the
// body thunk's own object.
func (c *Context) oakClassBuild(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___class_build", args, 4); err != nil {
		return nil, err
	}
	parents, _ := args[0].(*ListValue)
	var cargs []Value
	if l, ok := args[1].(*ListValue); ok {
		cargs = append(cargs, *l...)
	}
	if l, ok := args[2].(*ListValue); ok {
		cargs = append(cargs, *l...)
	}
	instance := ObjectValue{}
	if parents != nil {
		for _, parent := range *parents {
			if obj, ok := parent.(ObjectValue); ok {
				mergeObjectValue(instance, obj)
				continue
			}
			inst, err := c.evalFnCall(parent, false, append([]Value(nil), cargs...))
			if err != nil {
				return nil, err
			}
			obj, ok := inst.(ObjectValue)
			if !ok {
				return nil, &runtimeError{reason: fmt.Sprintf("Parent class %s must construct an object, got %s", parent, inst)}
			}
			mergeObjectValue(instance, obj)
		}
	}
	own, err := c.evalFnCall(args[3], false, nil)
	if err != nil {
		return nil, err
	}
	if own == nil || own.Eq(null) {
		return instance, nil
	}
	obj, ok := own.(ObjectValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("Inherited class body must construct an object, got %s", own)}
	}
	mergeObjectValue(instance, obj)
	return instance, nil
}

var inputReaderInit sync.Once
var inputReader *bufio.Reader

func initInputReader() {
	inputReader = bufio.NewReader(os.Stdin)
}

func (c *Context) oakInput(_ []Value) (Value, *runtimeError) {
	if c.eng.inputHook != nil {
		if line, ok := c.eng.inputHook(); ok {
			return ObjectValue{
				"type": AtomValue("data"),
				"data": MakeString(line),
			}, nil
		}
		return ObjectValue{
			"type":  AtomValue("error"),
			"error": MakeString("EOF"),
			"kind":  AtomValue("io"),
			"data":  MakeString(""),
		}, nil
	}
	inputReaderInit.Do(initInputReader)
	str, err := inputReader.ReadString('\n')
	if err == io.EOF {
		return ObjectValue{
			"type":  AtomValue("error"),
			"error": MakeString("EOF"),
			"kind":  AtomValue("io"),
			// if any data was read before encountering EOF, ensure the caller
			// still gets that data.
			"data": MakeString(str),
		}, nil
	} else if err != nil {
		return errObj(fmt.Sprintf("Could not read input: %s", err.Error())), nil
	}

	inputStr := strings.TrimSuffix(str, "\n")

	return ObjectValue{
		"type": AtomValue("data"),
		"data": MakeString(inputStr),
	}, nil
}

func (c *Context) oakPrint(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("print", args, 1); err != nil {
		return nil, err
	}

	outputString, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Unexpected argument to print: %s", args[0]),
		}
	}

	if c.eng.printHook != nil {
		return IntValue(c.eng.printHook(*outputString)), nil
	}
	n, _ := os.Stdout.Write(*outputString)
	return IntValue(n), nil
}

func (c *Context) oakLs(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("ls", args, 1); err != nil {
		return nil, err
	}

	dirPath, ok1 := args[0].(*StringValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call ls(%s)", args[0]),
		}
	}

	fileInfos, err := ioutil.ReadDir(dirPath.stringContent())
	if err != nil {
		return errObj(fmt.Sprintf("Could not list directory %s: %s", dirPath.stringContent(), err.Error())), nil
	}

	fileList := make(ListValue, len(fileInfos))
	for i, fi := range fileInfos {
		fileList[i] = ObjectValue{
			"name": MakeString(fi.Name()),
			"len":  IntValue(fi.Size()),
			"dir":  BoolValue(fi.IsDir()),
			"mod":  IntValue(fi.ModTime().Unix()),
		}
	}

	return ObjectValue{
		"type": AtomValue("data"),
		"data": &fileList,
	}, nil
}

// oakDepOrder — native topological ordering of Oak files by their import
// graph: every import('x') dependency lands before its dependent, std and
// the other heavily-imported libs first (most-dependents tie-break), cmd
// entry points last. lib/ stems take precedence when a cmd file shares the
// stem (cmd/hints must not shadow lib/hints). Bulk passes (hints --all,
// fmt --all) order 280+ files; the Go tokenizer scans each file in
// microseconds while the Oak-level equivalent costs minutes (std string
// ops are per-character recursions on the tree-walking VM).
func (c *Context) oakDepOrder(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("depOrder", args, 1); err != nil {
		return nil, err
	}
	lp, ok := args[0].(*ListValue)
	if !ok {
		return nil, &runtimeError{reason: "depOrder expects a list of file paths"}
	}
	list := *lp
	paths := make([]string, 0, len(list))
	for _, v := range list {
		if sv, ok := v.(*StringValue); ok {
			paths = append(paths, sv.stringContent())
		}
	}
	stems := map[string]string{}
	for _, p := range paths {
		if strings.Contains(p, "cmd/") {
			continue
		}
		stems[strings.TrimSuffix(filepath.Base(p), ".oak")] = p
	}
	for _, p := range paths {
		if !strings.Contains(p, "cmd/") {
			continue
		}
		stem := strings.TrimSuffix(filepath.Base(p), ".oak")
		if _, seen := stems[stem]; !seen {
			stems[stem] = p
		}
	}
	deps := map[string][]string{}
	depcount := map[string]int{}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			deps[p] = nil
			continue
		}
		tk := newTokenizer(string(data), p)
		toks := tk.tokenize()
		var ds []string
		for i := 0; i+2 < len(toks); i++ {
			if toks[i].kind == identifier && toks[i].payload == "import" &&
				toks[i+1].kind == leftParen && toks[i+2].kind == stringLiteral {
				if target, hit := stems[toks[i+2].payload]; hit && target != p {
					ds = append(ds, target)
					depcount[target]++
				}
			}
		}
		deps[p] = ds
	}
	done := map[string]bool{}
	order := make([]string, 0, len(paths))
	for len(order) < len(paths) {
		chosen := ""
		chosenCount := -1
		readyExists := false
		for _, p := range paths {
			if done[p] {
				continue
			}
			unmet := false
			for _, d := range deps[p] {
				if !done[d] {
					unmet = true
					break
				}
			}
			if unmet {
				continue
			}
			readyExists = true
			if depcount[p] > chosenCount {
				chosen = p
				chosenCount = depcount[p]
			}
		}
		if !readyExists {
			// cycle fallback: emit the most-referenced remaining file
			for _, p := range paths {
				if done[p] {
					continue
				}
				if depcount[p] > chosenCount {
					chosen = p
					chosenCount = depcount[p]
				}
			}
		}
		if chosen == "" {
			break
		}
		done[chosen] = true
		order = append(order, chosen)
	}
	out := make(ListValue, len(order))
	for i, p := range order {
		out[i] = MakeString(p)
	}
	return &out, nil
}

// sNativeStr extracts a string argument for the ___s_* natives.
func sNativeStr(args []Value, i int) (string, *runtimeError) {
	if sv, ok := args[i].(*StringValue); ok {
		return sv.stringContent(), nil
	}
	return "", &runtimeError{reason: fmt.Sprintf("___s_* argument %d is not a string", i+1)}
}

func (c *Context) oakSNativeIndexOf(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_indexof", args, 2); err != nil {
		return nil, err
	}
	s, e1 := sNativeStr(args, 0)
	if e1 != nil {
		return nil, e1
	}
	sub, e2 := sNativeStr(args, 1)
	if e2 != nil {
		return nil, e2
	}
	return IntValue(strings.Index(s, sub)), nil
}

func (c *Context) oakSNativeContains(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_contains", args, 2); err != nil {
		return nil, err
	}
	s, e1 := sNativeStr(args, 0)
	if e1 != nil {
		return nil, e1
	}
	sub, e2 := sNativeStr(args, 1)
	if e2 != nil {
		return nil, e2
	}
	return BoolValue(strings.Contains(s, sub)), nil
}

// oakSNativeIdents returns the distinct identifier-shaped tokens
// ([A-Za-z_$][A-Za-z0-9_$]*) of a string in first-occurrence order. It backs
// reachability analyses over generated source (e.g. the JS runtime tree-shake
// in lib/build-jsshake.oak), which a per-character Oak loop made ~1000x slower.
func (c *Context) oakSNativeIdents(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_idents", args, 1); err != nil {
		return nil, err
	}
	sv, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("___s_idents expects a string, got %s", args[0])}
	}
	return identTokens(*sv), nil
}

func isIdentStartByte(b byte) bool {
	return b == '_' || b == '$' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isIdentByte(b byte) bool {
	return isIdentStartByte(b) || (b >= '0' && b <= '9')
}

func identTokens(s []byte) *ListValue {
	seen := make(map[string]struct{}, 256)
	out := ListValue{}
	for i := 0; i < len(s); {
		b := s[i]
		if isIdentStartByte(b) {
			j := i + 1
			for j < len(s) && isIdentByte(s[j]) {
				j++
			}
			// property names (`x.addr`, `a?.b`) are never references to
			// top-level declarations; counting them kept unrelated runtime
			// functions alive whenever a field shared their name. `...spread`
			// is a real reference, so a `..`-preceded token still counts.
			if i > 0 && s[i-1] == '.' && !(i > 1 && s[i-2] == '.') {
				i = j
				continue
			}
			tok := string(s[i:j])
			if _, dup := seen[tok]; !dup {
				seen[tok] = struct{}{}
				out = append(out, MakeString(tok))
			}
			i = j
			continue
		}
		if b >= '0' && b <= '9' {
			// skip numeric literals whole so 0x1f / 1e9 tails are not names
			j := i + 1
			for j < len(s) && isIdentByte(s[j]) {
				j++
			}
			i = j
			continue
		}
		i++
	}
	return &out
}

func (c *Context) oakSNativeSplit(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_split", args, 2); err != nil {
		return nil, err
	}
	s, e1 := sNativeStr(args, 0)
	if e1 != nil {
		return nil, e1
	}
	sep, e2 := sNativeStr(args, 1)
	if e2 != nil {
		return nil, e2
	}
	var parts []string
	if sep == "" {
		// per-codepoint, matching Oak's split('abc') character mode
		parts = make([]string, 0, len(s))
		for _, r := range s {
			parts = append(parts, string(r))
		}
	} else {
		// empties preserved: 'a,,b' -> ['a', '', 'b'] (Oak semantics)
		parts = strings.Split(s, sep)
	}
	out := make(ListValue, len(parts))
	for i, p := range parts {
		out[i] = MakeString(p)
	}
	return &out, nil
}

func (c *Context) oakSNativeSlice(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_slice", args, 1); err != nil {
		return nil, err
	}
	s, e1 := sNativeStr(args, 0)
	if e1 != nil {
		return nil, e1
	}
	i := 0
	j := len(s)
	if len(args) > 1 {
		if iv, ok := args[1].(IntValue); ok {
			i = int(iv)
		}
	}
	if len(args) > 2 {
		if iv, ok := args[2].(IntValue); ok {
			j = int(iv)
		}
	}
	if i < 0 {
		i = 0
	}
	if j > len(s) {
		j = len(s)
	}
	if i >= j {
		return MakeString(""), nil
	}
	return MakeString(s[i:j]), nil
}

func (c *Context) oakSNativeReplace(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_replace", args, 3); err != nil {
		return nil, err
	}
	s, e1 := sNativeStr(args, 0)
	if e1 != nil {
		return nil, e1
	}
	old, e2 := sNativeStr(args, 1)
	if e2 != nil {
		return nil, e2
	}
	nw, e3 := sNativeStr(args, 2)
	if e3 != nil {
		return nil, e3
	}
	if old == "" {
		return MakeString(s), nil
	}
	return MakeString(strings.ReplaceAll(s, old, nw)), nil
}

// oakSortBy is the native fast path behind lib/sort.oak sort!:
// ___sort_by(xs, keys) stably reorders xs (and keys) in place by keys when
// every key is an int, every key a finite float, or every key a string, and
// returns xs. Any other key mix returns ? so the Oak quicksort handles it
// with the language's own < semantics.
func (c *Context) oakSortBy(args []Value) (Value, *runtimeError) {
	if len(args) < 2 {
		return null, nil
	}
	xs, ok1 := args[0].(*ListValue)
	keys, ok2 := args[1].(*ListValue)
	if !ok1 || !ok2 || len(*xs) != len(*keys) {
		return null, nil
	}
	n := len(*keys)
	if n < 2 {
		return xs, nil
	}
	perm := make([]int, n)
	for i := range perm {
		perm[i] = i
	}
	ks := *keys
	switch ks[0].(type) {
	case IntValue:
		v := make([]int64, n)
		for i, k := range ks {
			iv, ok := k.(IntValue)
			if !ok {
				return null, nil
			}
			v[i] = int64(iv)
		}
		sort.SliceStable(perm, func(a, b int) bool { return v[perm[a]] < v[perm[b]] })
	case FloatValue:
		v := make([]float64, n)
		for i, k := range ks {
			fv, ok := k.(FloatValue)
			if !ok || math.IsNaN(float64(fv)) {
				return null, nil
			}
			v[i] = float64(fv)
		}
		sort.SliceStable(perm, func(a, b int) bool { return v[perm[a]] < v[perm[b]] })
	case *StringValue:
		v := make([]string, n)
		for i, k := range ks {
			sv, ok := k.(*StringValue)
			if !ok {
				return null, nil
			}
			v[i] = sv.stringContent()
		}
		sort.SliceStable(perm, func(a, b int) bool { return v[perm[a]] < v[perm[b]] })
	default:
		return null, nil
	}
	sortedXs := make([]Value, n)
	sortedKs := make([]Value, n)
	for i, j := range perm {
		sortedXs[i] = (*xs)[j]
		sortedKs[i] = ks[j]
	}
	copy(*xs, sortedXs)
	if keys != xs {
		copy(*keys, sortedKs)
	}
	return xs, nil
}

func (c *Context) oakSNativeJoin(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___s_join", args, 1); err != nil {
		return nil, err
	}
	lp, ok := args[0].(*ListValue)
	if !ok {
		return nil, &runtimeError{reason: "___s_join expects a list of strings"}
	}
	sep := ""
	if len(args) > 1 {
		if sv, ok := args[1].(*StringValue); ok {
			sep = sv.stringContent()
		}
	}
	parts := make([]string, 0, len(*lp))
	for _, v := range *lp {
		if sv, ok := v.(*StringValue); ok {
			parts = append(parts, sv.stringContent())
		} else {
			return nil, &runtimeError{reason: "___s_join list element is not a string"}
		}
	}
	return MakeString(strings.Join(parts, sep)), nil
}

func (c *Context) oakRm(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("rm", args, 1); err != nil {
		return nil, err
	}

	rmPath, ok1 := args[0].(*StringValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call rm(%s)", args[0]),
		}
	}

	err := os.RemoveAll(rmPath.stringContent())
	if err != nil {
		return errObj(fmt.Sprintf("Could not remove %s: %s", rmPath.stringContent(), err.Error())), nil
	}

	return ObjectValue{
		"type": AtomValue("end"),
	}, nil
}

func (c *Context) oakMkdir(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("mkdir", args, 1); err != nil {
		return nil, err
	}

	dirPath, ok1 := args[0].(*StringValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call mkdir(%s)", args[0]),
		}
	}

	err := os.MkdirAll(dirPath.stringContent(), 0755)
	if err != nil {
		return errObj(fmt.Sprintf("Could not make a new directory %s: %s", dirPath.stringContent(), err.Error())), nil
	}

	return ObjectValue{
		"type": AtomValue("end"),
	}, nil
}

func (c *Context) oakStat(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("stat", args, 1); err != nil {
		return nil, err
	}

	statPath, ok1 := args[0].(*StringValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call stat(%s)", args[0]),
		}
	}

	fileInfo, err := os.Stat(statPath.stringContent())
	if err != nil {
		if os.IsNotExist(err) {
			return ObjectValue{
				"type": AtomValue("data"),
				"data": null,
			}, nil
		}
		return errObj(fmt.Sprintf("Could not stat file %s: %s", statPath.stringContent(), err.Error())), nil
	}

	return ObjectValue{
		"type": AtomValue("data"),
		"data": ObjectValue{
			"name": MakeString(fileInfo.Name()),
			"len":  IntValue(fileInfo.Size()),
			"dir":  BoolValue(fileInfo.IsDir()),
			"mod":  IntValue(fileInfo.ModTime().Unix()),
		},
	}, nil
}

func (c *Context) oakOpen(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("open", args, 1); err != nil {
		return nil, err
	}

	// flags arg is optional
	if len(args) < 2 {
		args = append(args, AtomValue("readwrite"))
	}

	// perm arg is optional
	if len(args) < 3 {
		args = append(args, IntValue(0644))
	}

	pathString, ok1 := args[0].(*StringValue)
	flagsAtom, ok2 := args[1].(AtomValue)
	permInt, ok3 := args[2].(IntValue)
	if !ok1 || !ok2 || !ok3 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call open(%s, %s, %s)", args[0], args[1], args[2]),
		}
	}

	var flags int
	switch string(flagsAtom) {
	case "readonly":
		flags = os.O_RDONLY
	case "readwrite":
		flags = os.O_RDWR | os.O_CREATE
	case "append":
		flags = os.O_RDWR | os.O_CREATE | os.O_APPEND
	case "truncate":
		flags = os.O_RDWR | os.O_CREATE | os.O_TRUNC
	case "exclusive":
		// Atomic create-new: never truncate an existing file or follow a final symlink.
		flags = os.O_RDWR | os.O_CREATE | os.O_EXCL
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Invalid flag for open(): %s", flagsAtom),
		}
	}

	file, err := os.OpenFile(pathString.stringContent(), flags, os.FileMode(permInt))
	if err != nil {
		return errObj(fmt.Sprintf("Could not open file: %s", err.Error())), nil
	}

	fd := file.Fd()

	c.eng.fdLock.Lock()
	defer c.eng.fdLock.Unlock()
	c.eng.fileMap[fd] = file

	return ObjectValue{
		"type": AtomValue("file"),
		"fd":   IntValue(fd),
	}, nil
}

func (c *Context) oakClose(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("close", args, 1); err != nil {
		return nil, err
	}

	fdInt, ok1 := args[0].(IntValue)
	if !ok1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call close(%s)", args[0]),
		}
	}

	c.eng.fdLock.Lock()
	defer c.eng.fdLock.Unlock()
	file, ok := c.eng.fileMap[uintptr(fdInt)]

	if !ok {
		return errObj(fmt.Sprintf("Unknown fd %d", fdInt)), nil
	}

	err := file.Close()
	if err != nil {
		return errObj(fmt.Sprintf("Could not close file: %s", err.Error())), nil
	}

	delete(c.eng.fileMap, uintptr(fdInt))

	return ObjectValue{
		"type": AtomValue("end"),
	}, nil
}

func (c *Context) oakRead(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("read", args, 3); err != nil {
		return nil, err
	}

	fdInt, ok1 := args[0].(IntValue)
	offsetInt, ok2 := args[1].(IntValue)
	lengthInt, ok3 := args[2].(IntValue)
	if !ok1 || !ok2 || !ok3 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call read(%s, %s, %s)", args[0], args[1], args[2]),
		}
	}

	c.eng.fdLock.Lock()
	file, ok := c.eng.fileMap[uintptr(fdInt)]
	c.eng.fdLock.Unlock()

	if !ok {
		return errObj(fmt.Sprintf("Unknown fd %d", fdInt)), nil
	}

	offset := int64(offsetInt)
	length := int64(lengthInt)

	_, err := file.Seek(offset, 0)
	if err != nil {
		return errObj(fmt.Sprintf("Error reading file during seek: %s", err.Error())), nil
	}

	readBuf := make([]byte, length)
	count, err := file.Read(readBuf)
	if err != nil && err != io.EOF {
		return errObj(fmt.Sprintf("Error reading file: %s", err.Error())), nil
	}

	fileData := StringValue(readBuf[:count])
	return ObjectValue{
		"type": AtomValue("data"),
		"data": &fileData,
	}, nil
}

func (c *Context) oakWrite(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("write", args, 3); err != nil {
		return nil, err
	}

	fdInt, ok1 := args[0].(IntValue)
	offsetInt, ok2 := args[1].(IntValue)
	dataString, ok3 := args[2].(*StringValue)
	if !ok1 || !ok2 || !ok3 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call write(%s, %s, %s)", args[0], args[1], args[2]),
		}
	}

	c.eng.fdLock.Lock()
	file, ok := c.eng.fileMap[uintptr(fdInt)]
	c.eng.fdLock.Unlock()
	if !ok {
		return errObj(fmt.Sprintf("Unknown fd %d", fdInt)), nil
	}

	offset := int64(offsetInt)
	writeBuf := []byte(*dataString)

	var err error
	if offset == -1 {
		_, err = file.Seek(0, 2) // "2" is relative to end of file
	} else {
		_, err = file.Seek(offset, 0)
	}
	if err != nil {
		return errObj(fmt.Sprintf("Error writing file during seek: %s", err.Error())), nil
	}

	_, err = file.Write(writeBuf)
	if err != nil && err != io.EOF {
		return errObj(fmt.Sprintf("Error writing file: %s", err.Error())), nil
	}

	return ObjectValue{
		"type": AtomValue("end"),
	}, nil
}

type oakHTTPHandler struct {
	ctx         *Context
	oakCallback Value
}

func (h oakHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := h.ctx
	cb := h.oakCallback

	// unmarshal request
	method := r.Method
	url := r.URL.String()
	headers := ObjectValue{}
	for key, values := range r.Header {
		headers[key] = MakeString(strings.Join(values, ","))
	}
	var body *StringValue
	if r.ContentLength == 0 {
		body = MakeString("")
	} else {
		bodyBuf, err := io.ReadAll(r.Body)
		if err != nil {
			ctx.Lock()
			_, rtErr := ctx.EvalFnValueAsync(cb, false, errObj(
				fmt.Sprintf("Could not read request in listen(), %s", err.Error()),
			))
			ctx.Unlock()

			if rtErr != nil {
				ctx.eng.reportErr(rtErr)
			}
		}
		bodyStr := StringValue(bodyBuf)
		body = &bodyStr
	}

	// construct request object to pass to Oak, call handler
	responseEnded := false
	responses := make(chan Value, 1)
	endHandler := func(args []Value) (Value, *runtimeError) {
		if err := ctx.requireArgLen("listen/end", args, 1); err != nil {
			return nil, err
		}

		if responseEnded {
			ctx.eng.reportErr(&runtimeError{
				reason: "listen/end called more than once",
			})
		}

		responseEnded = true
		responses <- args[0]

		return null, nil
	}

	go func() {
		ctx.Lock()
		defer ctx.Unlock()

		_, err := ctx.EvalFnValueAsync(cb, false, ObjectValue{
			"type": AtomValue("req"),
			"req": ObjectValue{
				"method":  MakeString(method),
				"url":     MakeString(url),
				"headers": headers,
				"body":    body,
			},
			"end": BuiltinFnValue{
				name: "end",
				fn:   endHandler,
			},
		})
		if err != nil {
			ctx.eng.reportErr(err)
		}
	}()

	// validate responses
	resp := <-responses
	rsp, isObject := resp.(ObjectValue)
	if !isObject {
		ctx.eng.reportErr(&runtimeError{
			reason: fmt.Sprintf("listen/end should return a response, got %s", resp),
		})
		return
	}

	// unmarshal response from the return value
	// response = { status, headers, body }
	statusVal, okStatus := rsp["status"]
	headersVal, okHeaders := rsp["headers"]
	bodyVal, okBody := rsp["body"]

	resStatus, okStatus := statusVal.(IntValue)
	resHeaders, okHeaders := headersVal.(ObjectValue)
	resBody, okBody := bodyVal.(*StringValue)

	if !okStatus || !okHeaders || !okBody {
		ctx.eng.reportErr(&runtimeError{
			reason: fmt.Sprintf("listen/end returned malformed response, %s", rsp),
		})
		return
	}

	// write values to response
	// Content-Length is automatically set for us by Go
	for k, v := range resHeaders {
		if str, isStr := v.(*StringValue); isStr {
			w.Header().Set(k, str.stringContent())
		} else {
			ctx.eng.reportErr(&runtimeError{
				reason: fmt.Sprintf("Could not set response header, value %s was not a string", v),
			})
			return
		}
	}

	code := int(resStatus)
	// guard against invalid HTTP codes, which cause Go panics
	// https://golang.org/src/net/http/server.go
	if code < 100 || code > 599 {
		ctx.eng.reportErr(&runtimeError{
			reason: fmt.Sprintf("Could not set response status code, code %d is not valid", code),
		})
		return
	}

	// status code write must follow all other header writes, since it sends
	// the status
	w.WriteHeader(int(resStatus))
	_, err := w.Write(*resBody)
	if err != nil {
		ctx.Lock()
		defer ctx.Unlock()

		_, rtErr := ctx.EvalFnValueAsync(cb, false, errObj(
			fmt.Sprintf("Error writing request body in listen/end: %s", err.Error()),
		))
		if rtErr != nil {
			ctx.eng.reportErr(rtErr)
		}
	}
}

func (ctx *Context) oakListen(args []Value) (Value, *runtimeError) {
	// listen() spawns concurrent event goroutines: flip the lock gate
	// (M1 TODO-06). Monotonic - never flips back to false.
	engConcurrent.Store(true)
	if err := ctx.requireArgLen("listen", args, 2); err != nil {
		return nil, err
	}

	host, ok1 := args[0].(*StringValue)
	cb := args[1]
	ok2 := ctx.isCallableValue(cb)
	if !ok1 || !ok2 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call listen(%s, %s)", args[0], args[1]),
		}
	}

	sendErr := func(msg string) {
		ctx.Lock()
		defer ctx.Unlock()

		_, err2 := ctx.EvalFnValueAsync(cb, false, errObj(msg))
		if err2 != nil {
			ctx.eng.reportErr(err2)
		}
	}

	server := &http.Server{
		Addr: host.stringContent(),
		Handler: oakHTTPHandler{
			ctx:         ctx,
			oakCallback: cb,
		},
	}

	ctx.eng.Add(1)
	go func() {
		defer ctx.eng.Done()
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			sendErr(fmt.Sprintf("Error starting http server in listen(): %s", err.Error()))
		}
	}()

	closer := func(_ []Value) (Value, *runtimeError) {
		// attempt graceful shutdown, concurrently, without blocking Oak
		// evaluation thread
		ctx.eng.Add(1)
		go func() {
			defer ctx.eng.Done()

			err := server.Shutdown(context.Background())
			if err != nil {
				sendErr(fmt.Sprintf("Could not close server in listen/close: %s", err.Error()))
			}
		}()

		return null, nil
	}

	return BuiltinFnValue{
		name: "close",
		fn:   closer,
	}, nil
}

func (c *Context) oakReq(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("req", args, 1); err != nil {
		return nil, err
	}

	argErr := runtimeError{
		reason: fmt.Sprintf("Mismatched types in call req(%s)", args[0]),
	}

	data, ok1 := args[0].(ObjectValue)
	if !ok1 {
		return nil, &argErr
	}

	// unmarshal request data
	methodVal, ok1 := data["method"]
	urlVal, ok2 := data["url"]
	headersVal, ok3 := data["headers"]
	bodyVal, ok4 := data["body"]

	// default args
	if !ok1 {
		methodVal = MakeString("GET")
		ok1 = true
	}
	if !ok3 {
		headersVal = ObjectValue{}
		ok3 = true
	}
	if !ok4 {
		bodyVal = MakeString("")
		ok4 = true
	}

	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, &argErr
	}

	method, ok1 := methodVal.(*StringValue)
	url, ok2 := urlVal.(*StringValue)
	headers, ok3 := headersVal.(ObjectValue)
	body, ok4 := bodyVal.(*StringValue)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		return nil, &argErr
	}

	client := &http.Client{
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			// do not follow redirects
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest(
		method.stringContent(),
		url.stringContent(),
		strings.NewReader(body.stringContent()),
	)
	if err != nil {
		return errObj(fmt.Sprintf("Could not initialize request in req(): %s", err.Error())), nil
	}

	// construct headers
	// Content-Length is automatically set for us by Go
	req.Header.Set("User-Agent", "") // remove Go's default user agent header
	for k, v := range headers {
		if valStr, ok := v.(*StringValue); ok {
			req.Header.Set(k, valStr.stringContent())
		} else {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Could not set request header, value %s is not a string", v),
			}
		}
	}

	// send request
	resp, err := client.Do(req)
	if err != nil {
		return errObj(fmt.Sprintf("Could not send request: %s", err.Error())), nil
	}
	defer resp.Body.Close()

	respStatus := IntValue(resp.StatusCode)
	respHeaders := ObjectValue{}
	for key, values := range resp.Header {
		respHeaders[key] = MakeString(strings.Join(values, ","))
	}

	var respBody *StringValue
	if resp.ContentLength == 0 {
		respBody = MakeString("")
	} else {
		buf, err := io.ReadAll(resp.Body)
		if err != nil {
			return errObj(fmt.Sprintf("Could not read response: %s", err.Error())), nil
		}
		strBuf := StringValue(buf)
		respBody = &strBuf
	}

	return ObjectValue{
		"type": AtomValue("resp"),
		"resp": ObjectValue{
			"status":  respStatus,
			"headers": respHeaders,
			"body":    respBody,
		},
	}, nil
}

type socketOptions struct {
	useTLS             bool
	serverTLS          bool
	serverName         string
	insecureSkipVerify bool
	certFile           string
	keyFile            string
}

func stringField(value Value, name string) (string, bool, *runtimeError) {
	if value == nil {
		return "", false, nil
	}
	str, ok := value.(*StringValue)
	if !ok {
		return "", false, &runtimeError{reason: fmt.Sprintf("%s must be a string, got %s", name, value)}
	}
	return str.stringContent(), true, nil
}

func boolField(value Value, name string) (bool, bool, *runtimeError) {
	if value == nil {
		return false, false, nil
	}
	b, ok := value.(BoolValue)
	if !ok {
		return false, false, &runtimeError{reason: fmt.Sprintf("%s must be a bool, got %s", name, value)}
	}
	return bool(b), true, nil
}

func parseSocketOptions(arg Value, name string) (socketOptions, *runtimeError) {
	if arg == nil {
		return socketOptions{}, nil
	}
	if _, ok := arg.(NullValue); ok {
		return socketOptions{}, nil
	}

	obj, ok := arg.(ObjectValue)
	if !ok {
		return socketOptions{}, &runtimeError{reason: fmt.Sprintf("%s must be an object, got %s", name, arg)}
	}

	options := socketOptions{}
	if value, ok := obj["tls"]; ok {
		parsed, _, err := boolField(value, name+".tls")
		if err != nil {
			return socketOptions{}, err
		}
		options.useTLS = parsed
	}
	if value, ok := obj["server"]; ok {
		parsed, _, err := boolField(value, name+".server")
		if err != nil {
			return socketOptions{}, err
		}
		options.serverTLS = parsed
	}
	if value, ok := obj["serverName"]; ok {
		parsed, _, err := stringField(value, name+".serverName")
		if err != nil {
			return socketOptions{}, err
		}
		options.serverName = parsed
	}
	if value, ok := obj["insecureSkipVerify"]; ok {
		parsed, _, err := boolField(value, name+".insecureSkipVerify")
		if err != nil {
			return socketOptions{}, err
		}
		options.insecureSkipVerify = parsed
	}
	if value, ok := obj["certFile"]; ok {
		parsed, _, err := stringField(value, name+".certFile")
		if err != nil {
			return socketOptions{}, err
		}
		options.certFile = parsed
	}
	if value, ok := obj["keyFile"]; ok {
		parsed, _, err := stringField(value, name+".keyFile")
		if err != nil {
			return socketOptions{}, err
		}
		options.keyFile = parsed
	}

	return options, nil
}

func tlsConfigFromOptions(options socketOptions) (*tls.Config, *runtimeError) {
	config := &tls.Config{
		InsecureSkipVerify: options.insecureSkipVerify,
		ServerName:         options.serverName,
	}

	if options.serverTLS {
		if options.certFile == "" || options.keyFile == "" {
			return nil, &runtimeError{reason: "TLS server mode requires certFile and keyFile"}
		}
		cert, err := tls.LoadX509KeyPair(options.certFile, options.keyFile)
		if err != nil {
			return nil, &runtimeError{reason: fmt.Sprintf("Could not load TLS certificate: %s", err.Error())}
		}
		config.Certificates = []tls.Certificate{cert}
	}

	return config, nil
}

func socketInfo(socket ObjectValue, conn net.Conn, isTLS bool) ObjectValue {
	return ObjectValue{
		"type":   AtomValue("ok"),
		"socket": socket,
		"remote": MakeString(conn.RemoteAddr().String()),
		"local":  MakeString(conn.LocalAddr().String()),
		"tls":    BoolValue(isTLS),
	}
}

func (c *Context) oakSocketConnect(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_connect", args, 1); err != nil {
		return nil, err
	}

	address, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("Mismatched types in call socket_connect(%s)", args[0])}
	}

	options := socketOptions{}
	if len(args) >= 2 {
		parsed, err := parseSocketOptions(args[1], "socket_connect options")
		if err != nil {
			return nil, err
		}
		options = parsed
	}

	var conn net.Conn
	var dialErr error
	c.Unlock()
	if options.useTLS {
		config, err := tlsConfigFromOptions(options)
		c.Lock()
		if err != nil {
			return nil, err
		}
		c.Unlock()
		conn, dialErr = tls.Dial("tcp", address.stringContent(), config)
		c.Lock()
	} else {
		conn, dialErr = net.Dial("tcp", address.stringContent())
		c.Lock()
	}
	if dialErr != nil {
		return errObj(fmt.Sprintf("Could not connect socket: %s", dialErr.Error())), nil
	}

	socket := c.storeSocket(conn, options.useTLS, false)
	return socketInfo(socket, conn, options.useTLS), nil
}

func (c *Context) oakSocketSend(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_send", args, 2); err != nil {
		return nil, err
	}

	socketConn, _, err := c.getSocket(args[0], "socket_send")
	if err != nil {
		return nil, err
	}

	data, ok := args[1].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: fmt.Sprintf("Second argument to socket_send must be a string, got %s", args[1])}
	}

	c.Unlock()
	written, writeErr := socketConn.conn.Write([]byte(data.stringContent()))
	c.Lock()
	if writeErr != nil {
		return errObj(fmt.Sprintf("Could not write socket data: %s", writeErr.Error())), nil
	}

	return ObjectValue{
		"type":  AtomValue("sent"),
		"bytes": IntValue(written),
	}, nil
}

func (c *Context) oakSocketRecv(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_recv", args, 2); err != nil {
		return nil, err
	}

	socketConn, id, err := c.getSocket(args[0], "socket_recv")
	if err != nil {
		return nil, err
	}

	size, ok := args[1].(IntValue)
	if !ok || size < 0 {
		return nil, &runtimeError{reason: fmt.Sprintf("Second argument to socket_recv must be a non-negative int, got %s", args[1])}
	}
	if size == 0 {
		return socketDataEvent([]byte{}), nil
	}

	buf := make([]byte, int(size))
	c.Unlock()
	count, readErr := socketConn.reader.Read(buf)
	c.Lock()
	if readErr != nil {
		if readErr == io.EOF {
			if count > 0 {
				return socketDataEvent(buf[:count]), nil
			}
			c.removeSocket(id)
			return socketClosedEvent(), nil
		}
		return errObj(fmt.Sprintf("Could not read socket data: %s", readErr.Error())), nil
	}

	return socketDataEvent(buf[:count]), nil
}

func (c *Context) oakSocketRecvExact(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_recv_exact", args, 2); err != nil {
		return nil, err
	}

	socketConn, id, err := c.getSocket(args[0], "socket_recv_exact")
	if err != nil {
		return nil, err
	}

	size, ok := args[1].(IntValue)
	if !ok || size < 0 {
		return nil, &runtimeError{reason: fmt.Sprintf("Second argument to socket_recv_exact must be a non-negative int, got %s", args[1])}
	}
	if size == 0 {
		return socketDataEvent([]byte{}), nil
	}

	buf := make([]byte, int(size))
	c.Unlock()
	_, readErr := io.ReadFull(socketConn.reader, buf)
	c.Lock()
	if readErr != nil {
		if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
			c.removeSocket(id)
		}
		return errObj(fmt.Sprintf("Could not read exact socket data: %s", readErr.Error())), nil
	}

	return socketDataEvent(buf), nil
}

func (c *Context) oakSocketRecvLine(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_recv_line", args, 1); err != nil {
		return nil, err
	}

	socketConn, id, err := c.getSocket(args[0], "socket_recv_line")
	if err != nil {
		return nil, err
	}

	c.Unlock()
	line, readErr := socketConn.reader.ReadString('\n')
	c.Lock()
	if readErr != nil {
		if readErr == io.EOF {
			if line != "" {
				return socketDataEvent([]byte(strings.TrimRight(line, "\r\n"))), nil
			}
			c.removeSocket(id)
			return socketClosedEvent(), nil
		}
		return errObj(fmt.Sprintf("Could not read socket line: %s", readErr.Error())), nil
	}

	return socketDataEvent([]byte(strings.TrimRight(line, "\r\n"))), nil
}

func (c *Context) oakSocketStartTLS(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_starttls", args, 1); err != nil {
		return nil, err
	}

	socketConn, id, err := c.getSocket(args[0], "socket_starttls")
	if err != nil {
		return nil, err
	}

	options := socketOptions{}
	if len(args) >= 2 {
		parsed, parseErr := parseSocketOptions(args[1], "socket_starttls options")
		if parseErr != nil {
			return nil, parseErr
		}
		options = parsed
	}

	config, configErr := tlsConfigFromOptions(options)
	if configErr != nil {
		return nil, configErr
	}

	var tlsConn *tls.Conn
	c.Unlock()
	if options.serverTLS {
		tlsConn = tls.Server(socketConn.conn, config)
	} else {
		tlsConn = tls.Client(socketConn.conn, config)
	}
	handshakeErr := tlsConn.Handshake()
	c.Lock()
	if handshakeErr != nil {
		return errObj(fmt.Sprintf("Could not upgrade socket to TLS: %s", handshakeErr.Error())), nil
	}

	socketConn.conn = tlsConn
	socketConn.reader = bufio.NewReader(tlsConn)
	socketConn.isTLS = true
	socketConn.serverTLS = options.serverTLS

	return socketInfo(socketObj(id), tlsConn, true), nil
}

func (c *Context) oakSocketClose(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("socket_close", args, 1); err != nil {
		return nil, err
	}

	socketConn, id, err := c.getSocket(args[0], "socket_close")
	if err != nil {
		return nil, err
	}

	c.Unlock()
	closeErr := socketConn.conn.Close()
	c.Lock()
	c.removeSocket(id)
	if closeErr != nil {
		return errObj(fmt.Sprintf("Could not close socket: %s", closeErr.Error())), nil
	}

	return socketClosedEvent(), nil
}

func (ctx *Context) oakSocketListen(args []Value) (Value, *runtimeError) {
	if err := ctx.requireArgLen("socket_listen", args, 2); err != nil {
		return nil, err
	}

	address, okAddress := args[0].(*StringValue)
	cb := args[1]
	okCb := ctx.isCallableValue(cb)
	if !okAddress || !okCb {
		return nil, &runtimeError{reason: fmt.Sprintf("Mismatched types in call socket_listen(%s, %s)", args[0], args[1])}
	}

	options := socketOptions{}
	if len(args) >= 3 {
		parsed, err := parseSocketOptions(args[2], "socket_listen options")
		if err != nil {
			return nil, err
		}
		options = parsed
	}

	sendErr := func(msg string) {
		ctx.Lock()
		defer ctx.Unlock()

		_, err2 := ctx.EvalFnValueAsync(cb, false, errObj(msg))
		if err2 != nil {
			ctx.eng.reportErr(err2)
		}
	}

	var listener net.Listener
	var listenErr error
	if options.useTLS {
		options.serverTLS = true
		config, err := tlsConfigFromOptions(options)
		if err != nil {
			return nil, err
		}
		listener, listenErr = tls.Listen("tcp", address.stringContent(), config)
	} else {
		listener, listenErr = net.Listen("tcp", address.stringContent())
	}
	if listenErr != nil {
		return errObj(fmt.Sprintf("Could not listen on socket: %s", listenErr.Error())), nil
	}

	ctx.eng.Add(1)
	go func() {
		defer ctx.eng.Done()
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				if ne, ok := acceptErr.(net.Error); ok && ne.Temporary() {
					sendErr(fmt.Sprintf("Temporary socket accept error: %s", acceptErr.Error()))
					continue
				}
				if strings.Contains(strings.ToLower(acceptErr.Error()), "closed") {
					return
				}
				sendErr(fmt.Sprintf("Error accepting socket connection: %s", acceptErr.Error()))
				return
			}

			socket := ctx.storeSocket(conn, options.useTLS, options.useTLS)

			ctx.Lock()
			_, cbErr := ctx.EvalFnValueAsync(cb, false, ObjectValue{
				"type":   AtomValue("connect"),
				"socket": socket,
				"remote": MakeString(conn.RemoteAddr().String()),
				"local":  MakeString(conn.LocalAddr().String()),
				"tls":    BoolValue(options.useTLS),
			})
			ctx.Unlock()
			if cbErr != nil {
				ctx.eng.reportErr(cbErr)
			}
		}
	}()

	closer := func(_ []Value) (Value, *runtimeError) {
		ctx.eng.Add(1)
		go func() {
			defer ctx.eng.Done()
			if err := listener.Close(); err != nil {
				sendErr(fmt.Sprintf("Could not close socket listener: %s", err.Error()))
			}
		}()
		return null, nil
	}

	return BuiltinFnValue{
		name: "close",
		fn:   closer,
	}, nil
}

func (c *Context) oakWSDial(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("ws_dial", args, 1); err != nil {
		return nil, err
	}

	urlVal, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call ws_dial(%s)", args[0]),
		}
	}

	requestHeaders := http.Header{}
	if len(args) >= 2 {
		headersObj, ok := args[1].(ObjectValue)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Second argument to ws_dial must be an object, got %s", args[1]),
			}
		}

		for key, value := range headersObj {
			valStr, ok := value.(*StringValue)
			if !ok {
				return nil, &runtimeError{
					reason: fmt.Sprintf("Header value %s for key %s must be a string", value, key),
				}
			}
			requestHeaders.Set(key, valStr.stringContent())
		}
	}

	dialer := websocket.Dialer{}
	conn, resp, err := dialer.Dial(urlVal.stringContent(), requestHeaders)
	if err != nil {
		status := IntValue(0)
		headers := ObjectValue{}
		if resp != nil {
			status = IntValue(resp.StatusCode)
			headers = makeHeaderObject(resp.Header)
			_ = resp.Body.Close()
		}

		return ObjectValue{
			"type":    AtomValue("error"),
			"error":   MakeString(err.Error()),
			"status":  status,
			"headers": headers,
		}, nil
	}

	status := IntValue(101)
	respHeaders := ObjectValue{}
	if resp != nil {
		status = IntValue(resp.StatusCode)
		respHeaders = makeHeaderObject(resp.Header)
		_ = resp.Body.Close()
	}

	return ObjectValue{
		"type":    AtomValue("ok"),
		"socket":  c.storeWebsocket(conn),
		"status":  status,
		"headers": respHeaders,
	}, nil
}

func (c *Context) oakWSSend(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("ws_send", args, 2); err != nil {
		return nil, err
	}

	conn, _, err := c.getWebsocket(args[0], "ws_send")
	if err != nil {
		return nil, err
	}

	data, ok := args[1].(*StringValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Second argument to ws_send must be a string, got %s", args[1]),
		}
	}

	messageType := websocket.TextMessage
	if len(args) >= 3 {
		opcode, ok := args[2].(IntValue)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Third argument to ws_send must be an int opcode, got %s", args[2]),
			}
		}
		messageType = int(opcode)
	}

	c.Unlock()
	writeErr := conn.WriteMessage(messageType, []byte(data.stringContent()))
	c.Lock()
	if writeErr != nil {
		return errObj(fmt.Sprintf("Could not write websocket message: %s", writeErr.Error())), nil
	}

	return ObjectValue{
		"type": AtomValue("sent"),
	}, nil
}

func (c *Context) oakWSRecv(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("ws_recv", args, 1); err != nil {
		return nil, err
	}

	conn, id, err := c.getWebsocket(args[0], "ws_recv")
	if err != nil {
		return nil, err
	}

	c.Unlock()
	messageType, payload, readErr := conn.ReadMessage()
	c.Lock()
	if readErr != nil {
		// Always remove the websocket on any read error: gorilla/websocket
		// marks the connection as permanently failed after any read error,
		// and a subsequent ReadMessage will panic with "repeated read on
		// failed websocket connection".
		c.removeWebsocket(id)

		if closeErr, ok := readErr.(*websocket.CloseError); ok {
			return websocketClosedEvent(closeErr.Code, closeErr.Text), nil
		}

		return errObj(fmt.Sprintf("Could not read websocket message: %s", readErr.Error())), nil
	}

	return websocketEvent(messageType, payload), nil
}

func (c *Context) oakWSClose(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("ws_close", args, 1); err != nil {
		return nil, err
	}

	conn, id, err := c.getWebsocket(args[0], "ws_close")
	if err != nil {
		return nil, err
	}

	closeCode := websocket.CloseNormalClosure
	closeText := ""
	if len(args) >= 2 {
		code, ok := args[1].(IntValue)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Second argument to ws_close must be an int close code, got %s", args[1]),
			}
		}
		closeCode = int(code)
	}
	if len(args) >= 3 {
		reason, ok := args[2].(*StringValue)
		if !ok {
			return nil, &runtimeError{
				reason: fmt.Sprintf("Third argument to ws_close must be a string reason, got %s", args[2]),
			}
		}
		closeText = reason.stringContent()
	}

	// Remove from map first so concurrent ws_recv callers get "not available"
	// instead of racing with conn.Close() (which panics in gorilla/websocket).
	c.removeWebsocket(id)

	frame := websocket.FormatCloseMessage(closeCode, closeText)
	c.Unlock()
	_ = conn.WriteControl(websocket.CloseMessage, frame, time.Now().Add(2*time.Second))
	closeErr := conn.Close()
	c.Lock()

	if closeErr != nil {
		return errObj(fmt.Sprintf("Could not close websocket: %s", closeErr.Error())), nil
	}

	return websocketClosedEvent(closeCode, closeText), nil
}

func (ctx *Context) oakWSListen(args []Value) (Value, *runtimeError) {
	if err := ctx.requireArgLen("ws_listen", args, 3); err != nil {
		return nil, err
	}

	host, okHost := args[0].(*StringValue)
	pathVal, okPath := args[1].(*StringValue)
	cb := args[2]
	okCb := ctx.isCallableValue(cb)
	if !okHost || !okPath || !okCb {
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call ws_listen(%s, %s, %s)", args[0], args[1], args[2]),
		}
	}

	sendErr := func(msg string) {
		ctx.Lock()
		defer ctx.Unlock()

		_, err2 := ctx.EvalFnValueAsync(cb, false, errObj(msg))
		if err2 != nil {
			ctx.eng.reportErr(err2)
		}
	}

	upgrader := websocket.Upgrader{
		CheckOrigin: func(_ *http.Request) bool {
			return true
		},
	}

	mux := http.NewServeMux()
	mux.HandleFunc(pathVal.stringContent(), func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			sendErr(fmt.Sprintf("Could not upgrade websocket connection: %s", err.Error()))
			return
		}

		socket := ctx.storeWebsocket(conn)
		headers := makeHeaderObject(r.Header)

		ctx.Lock()
		defer ctx.Unlock()

		_, cbErr := ctx.EvalFnValueAsync(cb, false, ObjectValue{
			"type":   AtomValue("connect"),
			"socket": socket,
			"req": ObjectValue{
				"method":  MakeString(r.Method),
				"url":     MakeString(r.URL.String()),
				"headers": headers,
			},
		})
		if cbErr != nil {
			ctx.eng.reportErr(cbErr)
		}
	})

	server := &http.Server{
		Addr:    host.stringContent(),
		Handler: mux,
	}

	ctx.eng.Add(1)
	go func() {
		defer ctx.eng.Done()
		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			sendErr(fmt.Sprintf("Error starting websocket server in ws_listen(): %s", err.Error()))
		}
	}()

	closer := func(_ []Value) (Value, *runtimeError) {
		ctx.eng.Add(1)
		go func() {
			defer ctx.eng.Done()

			err := server.Shutdown(context.Background())
			if err != nil {
				sendErr(fmt.Sprintf("Could not close websocket server in ws_listen/close: %s", err.Error()))
			}
		}()

		return null, nil
	}

	return BuiltinFnValue{
		name: "close",
		fn:   closer,
	}, nil
}

func (c *Context) oakSin(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("sin", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call sin(%s)", args[0]),
		}
	}

	return FloatValue(math.Sin(val)), nil
}

func (c *Context) oakCos(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("cos", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call cos(%s)", args[0]),
		}
	}

	return FloatValue(math.Cos(val)), nil
}

func (c *Context) oakTan(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("tan", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call tan(%s)", args[0]),
		}
	}

	return FloatValue(math.Tan(val)), nil
}

func (c *Context) oakAsin(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("asin", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call asin(%s)", args[0]),
		}
	}

	if val > 1 || val < -1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("asin() takes a number in range [-1, 1], got %f", val),
		}
	}

	return FloatValue(math.Asin(val)), nil
}

func (c *Context) oakAcos(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("acos", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call acos(%s)", args[0]),
		}
	}

	if val > 1 || val < -1 {
		return nil, &runtimeError{
			reason: fmt.Sprintf("acos() takes a number in range [-1, 1], got %f", val),
		}
	}

	return FloatValue(math.Acos(val)), nil
}

func (c *Context) oakAtan(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("atan", args, 1); err != nil {
		return nil, err
	}

	var val float64
	switch arg := args[0].(type) {
	case IntValue:
		val = float64(arg)
	case FloatValue:
		val = float64(arg)
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call atan(%s)", args[0]),
		}
	}

	return FloatValue(math.Atan(val)), nil
}

func (c *Context) oakPow(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("pow", args, 2); err != nil {
		return nil, err
	}

	var base float64
	var exp float64
	err := runtimeError{
		reason: fmt.Sprintf("Mismatched types in call pow(%s, %s)", args[0], args[1]),
	}

	switch arg := args[0].(type) {
	case IntValue:
		base = float64(arg)
	case FloatValue:
		base = float64(arg)
	default:
		return nil, &err
	}

	switch arg := args[1].(type) {
	case IntValue:
		exp = float64(arg)
	case FloatValue:
		exp = float64(arg)
	default:
		return nil, &err
	}

	if base == 0 && exp == 0 {
		return nil, &runtimeError{
			reason: "pow(0, 0) is not defined",
		}
	} else if base < 0 && float64(int64(exp)) != exp {
		return nil, &runtimeError{
			reason: "pow() of negative number to fractional exponent is not defined",
		}
	}

	return FloatValue(math.Pow(base, exp)), nil
}

func (c *Context) oakLog(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("log", args, 2); err != nil {
		return nil, err
	}

	var base float64
	var exp float64
	err := runtimeError{
		reason: fmt.Sprintf("Mismatched types in call log(%s, %s)", args[0], args[1]),
	}

	switch arg := args[0].(type) {
	case IntValue:
		base = float64(arg)
	case FloatValue:
		base = float64(arg)
	default:
		return nil, &err
	}

	switch arg := args[1].(type) {
	case IntValue:
		exp = float64(arg)
	case FloatValue:
		exp = float64(arg)
	default:
		return nil, &err
	}

	if base == 0 {
		return nil, &runtimeError{
			reason: "log(0, _) is not defined",
		}
	} else if exp == 0 {
		return nil, &runtimeError{
			reason: "log(_, 0) is not defined",
		}
	}

	// we use math.Log2 here because we want logs of base 2 to give exact
	// answers, where we care less about other bases
	return FloatValue(math.Log2(exp) / math.Log2(base)), nil
}

// ___runtime_lib returns the string content of the bundled standard library by
// the given name, or ? otherwise.
func (c *Context) rtLib(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("__runtime_lib", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		libName := arg.stringContent()
		if source, ok := snapshotLibSourceFrom(c.eng.snapshotFiles, libName); ok {
			return MakeString(string(source)), nil
		}
		if libSource, ok := stdlibSource(libName); ok {
			return MakeString(libSource), nil
		}
		return null, nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call ___runtime_lib(%s)", args[0]),
		}
	}
}

// ___runtime_lib? reports whether a bundled standard library by the given name exists
func (c *Context) rtIsLib(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("__runtime_lib?", args, 1); err != nil {
		return nil, err
	}

	switch arg := args[0].(type) {
	case *StringValue:
		libName := arg.stringContent()
		_, snapshot := snapshotLibSourceFrom(c.eng.snapshotFiles, libName)
		return BoolValue(snapshot || stdlibExists(libName)), nil
	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("Mismatched types in call ___runtime_lib?(%s)", args[0]),
		}
	}
}

// ___runtime_gc runs a garbage collection cycle for both Oak and the
// underlying Go runtime. It blocks until the GC cycle is complete.
func (c *Context) rtGC(_ []Value) (Value, *runtimeError) {
	runtime.GC()
	return null, nil
}

// ___runtime_mem reports a dictionary of memory usage statistics for diagnostics
func (c *Context) rtMem(_ []Value) (Value, *runtimeError) {
	memStats := runtime.MemStats{}
	runtime.ReadMemStats(&memStats)
	return ObjectValue{
		// number of allocations
		"allocs": IntValue(memStats.Mallocs),
		"frees":  IntValue(memStats.Frees),
		"live":   IntValue(memStats.Mallocs - memStats.Frees),
		// number of bytes
		"heap": IntValue(memStats.HeapAlloc),
		"virt": IntValue(memStats.HeapSys),
		// total gc cycles count
		"gcs": IntValue(memStats.NumGC),
	}, nil
}

// ___runtime_proc returns metadata about the current process
func (c *Context) rtProc(_ []Value) (Value, *runtimeError) {
	var exeValue Value
	execPath, err := os.Executable()
	if err == nil {
		exeValue = MakeString(execPath)
	} else {
		exeValue = null
	}

	return ObjectValue{
		"pid": IntValue(os.Getpid()),
		"exe": exeValue,
	}, nil
}

// ___runtime_go_version returns the Go version
func (c *Context) rtGoVersion(_ []Value) (Value, *runtimeError) {
	return MakeString(runtime.Version()), nil
}

// ___runtime_sys_info returns system information
func (c *Context) rtSysInfo(_ []Value) (Value, *runtimeError) {
	// cwd: the process working directory (os.Getwd), exposed so Oak-side
	// guards (e.g. the hints CD guard) can confine writes to the project
	// being operated on without trusting PWD env vars or path spelling.
	cwd, cwdErr := os.Getwd()
	cwdStr := ""
	if cwdErr == nil {
		cwdStr = cwd
	}
	return ObjectValue{
		"os":   MakeString(runtime.GOOS),
		"arch": MakeString(runtime.GOARCH),
		"cpus": IntValue(runtime.NumCPU()),
		"cwd":  MakeString(cwdStr),
	}, nil
}

// realPathForWrite resolves existing ancestors even when the final path does
// not exist. A dangling link or other resolution failure is not a safe path.
// This is a path check, not an atomic defense against concurrent replacement.
func realPathForWrite(p string) string {
	if p == "" {
		return ""
	}
	var abs string
	if filepath.IsAbs(p) {
		abs = p
	} else {
		// Drive-relative paths on Windows have per-drive semantics, not cwd semantics.
		if filepath.VolumeName(p) != "" {
			return ""
		}
		cwd, err := os.Getwd()
		if err != nil {
			return ""
		}
		abs = cwd + string(filepath.Separator) + p
	}
	if rp, err := filepath.EvalSymlinks(abs); err == nil {
		return rp
	}
	// Walk parent traversals from the physical root instead of cleaning them
	// lexically across symlinks. A traversal through a missing component is
	// ambiguous and is refused.
	parts := strings.Split(filepath.ToSlash(abs), "/")
	hasParent := false
	for _, part := range parts {
		if part == ".." {
			hasParent = true
			break
		}
	}
	if hasParent {
		volume := filepath.VolumeName(abs)
		current := volume + string(filepath.Separator)
		missing := false
		for _, part := range strings.Split(filepath.ToSlash(abs[len(volume):]), "/") {
			switch part {
			case "", ".":
				continue
			case "..":
				if missing {
					return ""
				}
				info, err := os.Stat(current)
				if err != nil || !info.IsDir() {
					return ""
				}
				current = filepath.Dir(current)
			default:
				next := filepath.Join(current, part)
				if missing {
					current = next
					continue
				}
				if rp, err := filepath.EvalSymlinks(next); err == nil {
					current = rp
					continue
				}
				if _, err := os.Lstat(next); !os.IsNotExist(err) {
					return ""
				}
				missing = true
				current = next
			}
		}
		return current
	}
	current := filepath.Clean(abs)
	var missing []string
	for {
		if rp, err := filepath.EvalSymlinks(current); err == nil {
			for i := len(missing) - 1; i >= 0; i-- {
				rp = filepath.Join(rp, missing[i])
			}
			return rp
		}
		// If the entry exists, resolution failed for another reason (including
		// a dangling link). Do not turn it into a lexical path.
		if _, err := os.Lstat(current); !os.IsNotExist(err) {
			return ""
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		missing = append(missing, filepath.Base(current))
		current = parent
	}
}

// rtRealpath returns a symlink-resolved absolute path, including the nearest
// existing ancestor for a missing leaf. An empty string means resolution failed.
func (c *Context) rtRealpath(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_realpath", args, 1); err != nil {
		return nil, err
	}
	p, ok := args[0].(*StringValue)
	if !ok {
		return MakeString(""), nil
	}
	return MakeString(realPathForWrite(string(*p))), nil
}

// rtSelfExe returns the absolute path of the running executable, so
// maintenance scripts (e.g. tools/selfupdate.oak) can splice the running
// binary's own trailer regardless of how it was invoked.
func (c *Context) rtSelfExe(_ []Value) (Value, *runtimeError) {
	exePath, err := os.Executable()
	if err != nil {
		return MakeString(""), nil
	}
	return MakeString(exePath), nil
}

// rtLstat classifies an installation target without following final symlinks.
func (c *Context) rtLstat(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_lstat", args, 1); err != nil {
		return nil, err
	}
	path, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: "___runtime_lstat expects a string"}
	}
	info, err := os.Lstat(path.stringContent())
	if os.IsNotExist(err) {
		return ObjectValue{"type": AtomValue("missing")}, nil
	}
	if err != nil {
		return errObj(fmt.Sprintf("Could not inspect %s: %s", path.stringContent(), err)), nil
	}
	if info.Mode().IsRegular() {
		return ObjectValue{"type": AtomValue("file")}, nil
	}
	return ObjectValue{"type": AtomValue("other")}, nil
}

// rtRestoreFile restores a backup without overwriting an existing destination.
// If hard links are unavailable, the caller retains the backup for recovery.
func (c *Context) rtRestoreFile(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_restore_file", args, 2); err != nil {
		return nil, err
	}
	src, ok1 := args[0].(*StringValue)
	dst, ok2 := args[1].(*StringValue)
	if !ok1 || !ok2 {
		return nil, &runtimeError{reason: "___runtime_restore_file expects two strings"}
	}
	if err := os.Link(src.stringContent(), dst.stringContent()); err != nil {
		return BoolValue(false), nil
	}
	// Keep both names if removal fails. Neither copy is overwritten.
	return BoolValue(os.Remove(src.stringContent()) == nil), nil
}

// rtMove renames src to dst (atomic same-filesystem replace). Self-update
// flows write the new binary image to <exe>.new and move it over the exe.
func (c *Context) rtMove(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_move", args, 2); err != nil {
		return nil, err
	}
	src, ok1 := args[0].(*StringValue)
	dst, ok2 := args[1].(*StringValue)
	if !ok1 || !ok2 {
		return nil, &runtimeError{reason: "___runtime_move expects two strings"}
	}
	if err := os.Rename(string(*src), string(*dst)); err != nil {
		return BoolValue(false), nil
	}
	return BoolValue(true), nil
}

// rtTempDir creates a unique private staging directory on the destination's
// filesystem. Callers own it and must remove it when finished.
func (c *Context) rtTempDir(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_tempdir", args, 1); err != nil {
		return nil, err
	}
	parent, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: "___runtime_tempdir expects a string"}
	}
	dir, err := os.MkdirTemp(parent.stringContent(), ".magnolia-pack-*")
	if err != nil {
		return null, nil
	}
	return MakeString(dir), nil
}

// rtChmod sets the file mode so self-update can keep the target executable:
// fs.writeFile creates 0644, and the atomic rename would otherwise replace
// the running binary with a non-executable image.
func (c *Context) rtChmod(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("___runtime_chmod", args, 2); err != nil {
		return nil, err
	}
	path, ok := args[0].(*StringValue)
	mode, ok2 := args[1].(IntValue)
	if !ok || !ok2 {
		return nil, &runtimeError{reason: "___runtime_chmod expects a string and an int"}
	}
	if err := os.Chmod(string(*path), os.FileMode(uint32(mode))); err != nil {
		return BoolValue(false), nil
	}
	return BoolValue(true), nil
}

// ___runtime_sockets inventories every live connection the engine owns, so
// Magnolia code can introspect runtime state from inside the language without
// reaching into host internals. Lists are sorted by id for determinism.
func (c *Context) rtSockets(_ []Value) (Value, *runtimeError) {
	c.eng.netLock.Lock()
	socketIDs := make([]int, 0, len(c.eng.socketConns))
	for id := range c.eng.socketConns {
		socketIDs = append(socketIDs, int(id))
	}
	sort.Ints(socketIDs)
	sockets := ListValue{}
	for _, id := range socketIDs {
		conn := c.eng.socketConns[int64(id)]
		sockets = append(sockets, ObjectValue{
			"id":     IntValue(id),
			"tls":    BoolValue(conn.isTLS),
			"server": BoolValue(conn.serverTLS),
		})
	}
	wsIDs := make([]int, 0, len(c.eng.wsConns))
	for id := range c.eng.wsConns {
		wsIDs = append(wsIDs, int(id))
	}
	sort.Ints(wsIDs)
	websockets := ListValue{}
	for _, id := range wsIDs {
		websockets = append(websockets, ObjectValue{"id": IntValue(id)})
	}
	c.eng.netLock.Unlock()

	return ObjectValue{
		"sockets":    &sockets,
		"websockets": &websockets,
	}, nil
}

// ___runtime_chans inventories the engine's Go-interop channels so Magnolia
// code can see live channel state from inside the language.
func (c *Context) rtChans(_ []Value) (Value, *runtimeError) {
	c.eng.chanLock.Lock()
	ids := make([]int, 0, len(c.eng.chanMap))
	for id := range c.eng.chanMap {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	chans := ListValue{}
	for _, id := range ids {
		ch := c.eng.chanMap[int64(id)]
		chans = append(chans, ObjectValue{
			"id":     IntValue(id),
			"cap":    IntValue(cap(ch)),
			"queued": IntValue(len(ch)),
		})
	}
	c.eng.chanLock.Unlock()

	return ObjectValue{"channels": &chans}, nil
}

// ___runtime_drop_chans removes every channel handle from the engine registry
// without closing the underlying Go channels; orphaned channels become
// unreachable and are collected. Returns how many handles were dropped.
func (c *Context) rtDropChans(_ []Value) (Value, *runtimeError) {
	c.eng.chanLock.Lock()
	dropped := len(c.eng.chanMap)
	c.eng.chanMap = map[int64]chan Value{}
	c.eng.chanLock.Unlock()

	return IntValue(dropped), nil
}

// ___runtime_files inventories the engine's open file descriptors.
func (c *Context) rtFiles(_ []Value) (Value, *runtimeError) {
	c.eng.fdLock.Lock()
	fds := make([]int, 0, len(c.eng.fileMap))
	for fd := range c.eng.fileMap {
		fds = append(fds, int(fd))
	}
	sort.Ints(fds)
	files := ListValue{}
	for _, fd := range fds {
		f := c.eng.fileMap[uintptr(fd)]
		entry := ObjectValue{"fd": IntValue(fd)}
		if f != nil {
			entry["name"] = MakeString(f.Name())
		}
		files = append(files, entry)
	}
	c.eng.fdLock.Unlock()

	return ObjectValue{"files": &files}, nil
}

// ___runtime_close_files force-closes every file descriptor the engine owns
// and empties the registry; later operations on those files fail, which is the
// point of unconditional control. Returns how many files were closed.
func (c *Context) rtCloseFiles(_ []Value) (Value, *runtimeError) {
	c.eng.fdLock.Lock()
	closed := 0
	for fd, f := range c.eng.fileMap {
		if f != nil {
			f.Close()
		}
		delete(c.eng.fileMap, fd)
		closed++
	}
	c.eng.fdLock.Unlock()

	return IntValue(closed), nil
}

// ___runtime_close_all force-closes every live connection the engine owns and
// drops the handles, giving Magnolia code unconditional runtime control over
// the network state. Returns how many connections were closed per kind.
func (c *Context) rtCloseAll(_ []Value) (Value, *runtimeError) {
	c.eng.netLock.Lock()
	closedSockets := 0
	for id, conn := range c.eng.socketConns {
		if conn.conn != nil {
			conn.conn.Close()
		}
		delete(c.eng.socketConns, id)
		closedSockets++
	}
	closedWebsockets := 0
	for id, conn := range c.eng.wsConns {
		if conn != nil {
			conn.Close()
		}
		delete(c.eng.wsConns, id)
		closedWebsockets++
	}
	c.eng.netLock.Unlock()

	return ObjectValue{
		"sockets":    IntValue(closedSockets),
		"websockets": IntValue(closedWebsockets),
	}, nil
}

// oakBytecodeCall implements the bytecode() builtin.
// Usage: with bytecode([arg1, arg2]) fn(arg1, arg2) { body }
// Compiles the given function body to bytecode and executes it via the VM.
// Compiled chunks are cached per *fnNode so repeated calls skip recompilation.
// VM structs are pooled to reduce allocation overhead.
func (c *Context) oakBytecodeCall(args []Value) (Value, *runtimeError) {
	if len(args) < 2 {
		return nil, &runtimeError{
			reason: "bytecode() requires 2 arguments: argument list and function",
		}
	}

	argList, ok := args[0].(*ListValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("first argument to bytecode() must be a list, got %s", args[0]),
		}
	}
	fnArgs := []Value(*argList)

	fn := args[1]

	switch f := fn.(type) {
	case FnValue:
		// Look up or compile the chunk for this function definition
		chunk := c.getOrCompileChunk(f.defn)

		// Build initial locals: bind named params, then rest arg
		initVals := normalizeCallArgs(len(f.defn.args), fnArgs)
		if f.defn.restArg != "" {
			var restList ListValue
			if len(fnArgs) > len(f.defn.args) {
				restList = ListValue(fnArgs[len(f.defn.args):])
			} else {
				restList = ListValue{}
			}
			initVals = append(initVals[:len(f.defn.args)], &restList)
		}

		vm := acquireVM(chunk, c)
		vm.initLocals = initVals
		// Bridge the enclosing tree-walker scope so upvalues (map, filter, etc.) resolve
		vm.outerScope = bridgeToVmScope(&f.scope)
		result, err := vm.run()
		releaseVM(vm)
		return result, err

	case *closureVal:
		// If the closureVal has a preserved AST, compile via cache and run
		// in a pooled VM for consistent performance in both execution modes.
		if f.defn != nil {
			chunk := c.getOrCompileChunk(f.defn)
			initVals := normalizeCallArgs(len(f.defn.args), fnArgs)
			if f.defn.restArg != "" {
				var restList ListValue
				if len(fnArgs) > len(f.defn.args) {
					restList = ListValue(fnArgs[len(f.defn.args):])
				} else {
					restList = ListValue{}
				}
				initVals = append(initVals[:len(f.defn.args)], &restList)
			}
			vm := acquireVM(chunk, c)
			vm.initLocals = initVals
			// Use the closureVal's captured scope for upvalue resolution
			vm.outerScope = f.parentScope
			result, err := vm.run()
			releaseVM(vm)
			return result, err
		}
		if f.call != nil {
			return f.call(fnArgs)
		}
		return c.evalFnCall(fn, false, fnArgs)

	case BuiltinFnValue:
		return f.fn(fnArgs)

	default:
		return nil, &runtimeError{
			reason: fmt.Sprintf("second argument to bytecode() must be a function, got %s", fn),
		}
	}
}

// getOrCompileChunk returns a cached bytecodeChunk for the given fnNode,
// compiling it on the first call and caching for subsequent calls.
func (c *Context) getOrCompileChunk(defn *fnNode) *bytecodeChunk {
	eng := c.eng

	eng.bytecodeCacheLock.RLock()
	chunk, ok := eng.bytecodeCache[defn]
	eng.bytecodeCacheLock.RUnlock()
	if ok {
		return chunk
	}

	// Compile
	co := newCompiler()
	// Push a sentinel parent scope so the compiler knows this is a function body,
	// not top-level code. Without this, unknown identifiers (imports, builtins)
	// would be forward-declared as locals (loading null) instead of emitting
	// LOAD_UPVAL to search the enclosing scope chain at runtime.
	co.parentLocals = append(co.parentLocals, []string{"_outer_"})
	for _, paramName := range defn.args {
		co.declareLocal(paramName)
	}
	if defn.restArg != "" {
		co.declareLocal(defn.restArg)
	}
	co.compileNodeTail(defn.body, true)
	co.emitOp(opHalt)

	topNames := make([]string, len(co.locals))
	copy(topNames, co.locals)

	chunk = &bytecodeChunk{
		code:          co.code,
		constants:     co.constants,
		functions:     co.functions,
		topLevelNames: topNames,
		sourceMap:     co.sourceMap,
	}

	eng.bytecodeCacheLock.Lock()
	eng.bytecodeCache[defn] = chunk
	eng.bytecodeCacheLock.Unlock()

	return chunk
}

// oakInterpreterCall implements the interpreter() builtin.
// Usage: with interpreter([arg1, arg2]) fn(arg1, arg2) { body }
// Evaluates the given function using the tree-walking interpreter with TCO.
// When called in --bytecode mode, closureVals with preserved AST are converted
// to FnValues so the body is genuinely tree-walked instead of dispatched back
// to the bytecode VM.
func (c *Context) oakInterpreterCall(args []Value) (Value, *runtimeError) {
	if len(args) < 2 {
		return nil, &runtimeError{
			reason: "interpreter() requires 2 arguments: argument list and function",
		}
	}

	argList, ok := args[0].(*ListValue)
	if !ok {
		return nil, &runtimeError{
			reason: fmt.Sprintf("first argument to interpreter() must be a list, got %s", args[0]),
		}
	}
	fnArgs := []Value(*argList)

	fn := args[1]

	// If fn is a bytecode closureVal with preserved AST, convert to FnValue
	// so evalFnCall tree-walks the body instead of calling cv.call() (bytecode).
	if cv, ok := fn.(*closureVal); ok && cv.defn != nil {
		fn = FnValue{
			defn:  cv.defn,
			scope: c.bridgeVmScope(cv.parentScope),
		}
	}

	// Use thunkable=true to enable tail-call optimization
	v, err := c.evalFnCall(fn, true, fnArgs)
	if err != nil {
		return nil, err
	}
	// Unwrap thunks for TCO
	for {
		thunk, isThunk := v.(thunkValue)
		if !isThunk {
			return v, nil
		}
		v, err = c.evalExprWithOpt(thunk.defn.body, thunk.scope, true)
		if err != nil {
			return nil, err
		}
	}
}
