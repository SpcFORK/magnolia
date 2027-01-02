// c10hoist.go implements wave C10 of the hyper-optimization plan (§19.23):
// hoist capture-free named nested functions to module scope so the C code
// generator registers them as plain module functions instead of per-call
// boxed closures (mg_cb dispatch + closure allocation on every iteration).
//
// The pass runs on the module program block inside runOak's pmap worker,
// before transpile/analyze/wrapModule. It is implemented in Go because the
// equivalent Oak pass must recurse over the whole AST and the host VM
// silently drops deep Oak recursion (plan §19.23 walk-stall notes).
//
// Eligibility for a named fn F declared inside fn G's body:
//  1. F's body contains no nested fn/class nodes (any depth).
//  2. F's body references no identifier bound in G (params or locals) —
//     such refs are closure captures that would break after re-parenting.
//  3. F's name is fresh: not a module-scope name, not bound or written in
//     an enclosing scope, not a host builtin, unique among hoisted fns.
//  4. Every F-body reference that is not own/enclosing/module/builtin
//     resolves to another nested fn that is itself hoisted (fixpoint), so
//     sibling calls keep resolving after the move.
//
// Self-recursion (F calling F) is preserved: refs to F's own name resolve
// to the module registration after the hoist. Module-global references
// (top-level := names) stay valid because the hoisted fn re-parents into
// that same module scope.
//
// The transform is semantics-preserving for the C target only (gated by
// Target = 'c' in runOak); interp/bytecode paths never see it, so sweep
// parity (-n == -b == --c) validates it end to end.
package runtime

// c10ChildKeys lists AST object keys that may hold child nodes (a single
// node object or a list of nodes). Keys holding scalars — identifier vals,
// fn args as strings, tok positions, atom ops — fall through the
// ObjectValue / *ListValue type checks and are skipped.
//
// "function" is the callee of a fnCall node. It was missing (only "fn" was
// listed), so callee identifiers were invisible to every scan: a nested fn
// that only CALLED an enclosing closure (sort!'s quicksort -> partition, or
// a param like pred(x)) looked capture-free and was hoisted, leaving the
// call dangling at module scope.
var c10ChildKeys = []string{
	"args", "restArg", "body", "exprs", "branches", "target", "cond",
	"left", "right", "fn", "function", "elems", "entries", "key", "val",
	"staticExprs", "parents", "decls",
}

// c10Builtins is the host's global function registry (Context.LoadBuiltins).
// A hoisted fn may not shadow any of these: bare calls would re-resolve.
var c10Builtins = map[string]bool{
	"import": true, "int": true, "float": true, "atom": true,
	"string": true, "codepoint": true, "char": true, "type": true,
	"name": true, "csof": true, "len": true, "keys": true,
	"___stdlibs": true, "args": true, "env": true, "time": true,
	"nanotime": true, "rand": true, "srand": true, "wait": true,
	"exit": true, "exec": true, "sysproc": true, "syscall": true,
	"win_msg_loop": true, "utf16": true, "bits": true, "addr": true,
	"___runtime_jit_compile": true, "___runtime_jit_call": true,
	"___runtime_jit_call_many": true, "___runtime_jit_free": true,
	"pointer": true, "memread": true, "memwrite": true, "go": true,
	"lock_thread": true, "unlock_thread": true, "make_chan": true,
	"chan_send": true, "chan_recv": true, "chan_try_recv": true, "chan_try_send": true,
	"input": true, "print": true, "ls": true, "rm": true, "mkdir": true,
	"stat": true, "open": true, "close": true, "read": true,
	"write": true, "listen": true, "req": true, "socket_connect": true,
	"socket_send": true, "socket_recv": true, "socket_recv_exact": true,
	"socket_recv_line": true, "socket_starttls": true,
	"socket_close": true, "socket_listen": true, "ws_dial": true,
	"ws_send": true, "ws_recv": true, "ws_close": true, "ws_listen": true,
	"sin": true, "cos": true, "tan": true, "asin": true, "acos": true,
	"atan": true, "pow": true, "log": true, "___runtime_lib": true,
	"___runtime_lib?": true, "___runtime_gc": true,
	"___runtime_mem": true, "___runtime_proc": true,
	"___runtime_go_version": true, "___runtime_sys_info": true,
	"bytecode": true, "interpreter": true, "c10hoist": true,
}

// c10Cand records one nested-fn candidate awaiting eligibility.
type c10Cand struct {
	fnode ObjectValue
	name  string
	own   map[string]bool // params + restArg + := locals of the candidate
	enc   map[string]bool // union of ancestor-fn params + locals
	body  Value
}

// c10Children returns the child node values of an AST object.
func c10Children(o ObjectValue) []Value {
	var out []Value
	for _, k := range c10ChildKeys {
		v, ok := o[k]
		if !ok {
			continue
		}
		switch vv := v.(type) {
		case ObjectValue:
			out = append(out, vv)
		case *ListValue:
			out = append(out, *vv...)
		}
	}
	return out
}

// c10Str extracts an Oak string value (identifier val, fn name, param).
func c10Str(v Value) string {
	switch sv := v.(type) {
	case *StringValue:
		return string(*sv)
	}
	return ""
}

// c10Node asserts v is an AST object and returns it with its type atom.
func c10Node(v Value) (ObjectValue, string) {
	o, ok := v.(ObjectValue)
	if !ok {
		return nil, ""
	}
	t, _ := o["type"].(AtomValue)
	return o, string(t)
}

// oakC10Hoist is the host builtin: rewrite a module program block in place.
func (c *Context) oakC10Hoist(args []Value) (Value, *runtimeError) {
	if err := c.requireArgLen("c10hoist", args, 1); err != nil {
		return nil, err
	}
	prog, ok := args[0].(ObjectValue)
	if !ok {
		return args[0], nil
	}
	if t, _ := prog["type"].(AtomValue); string(t) != "block" {
		return args[0], nil
	}
	c10HoistModule(prog)
	return prog, nil
}

// c10HoistModule moves eligible named nested fns to the front of the module
// block. Exclusive ownership of prog is assumed (one pmap worker per
// module); no Value locks are taken.
func c10HoistModule(prog ObjectValue) int {
	exprsV, ok := prog["exprs"].(*ListValue)
	if !ok {
		return 0
	}
	modNames := c10ModuleNames(exprsV)
	writes := map[string]bool{}
	c10CollectWrites(prog, writes)
	var cands []c10Cand
	c10WalkScope(prog, nil, modNames, &cands)
	if len(cands) == 0 {
		return 0
	}

	// eligibility pass
	var kept []c10Cand
	for _, h := range cands {
		if c10HasInnerFn(h.body) {
			continue // contains fn/class nodes: stays a closure
		}
		if c10FreeHit(h.body, h.own, h.enc, h.name) {
			continue // captures an enclosing-fn binding
		}
		if c10LocalShadowsEnc(h) {
			continue // `x := x + 1` reads the enclosing x before binding its own
		}
		if h.name == "_" || writes[h.name] {
			continue // name reassigned somewhere: cannot re-parent safely
		}
		if modNames[h.name] || h.enc[h.name] || h.own[h.name] || c10Builtins[h.name] {
			continue // collision with module scope, shadow, or builtin
		}
		kept = append(kept, h)
	}

	// fixpoint: a candidate referencing a nested-fn name that is not itself
	// hoisted (sibling closure) would dangle at module scope
	for len(kept) > 0 {
		names := make(map[string]bool, len(kept))
		for _, h := range kept {
			names[h.name] = true
		}
		var next []c10Cand
		for _, h := range kept {
			if !c10UnresolvedHit(h.body, h.own, h.enc, h.name, modNames, names) {
				next = append(next, h)
			}
		}
		if len(next) == len(kept) {
			break
		}
		kept = next
	}

	// duplicate names: none of them (calls would collapse onto one symbol)
	counts := make(map[string]int, len(kept))
	for _, h := range kept {
		counts[h.name]++
	}
	var final []c10Cand
	for _, h := range kept {
		if counts[h.name] == 1 {
			final = append(final, h)
		}
	}
	if len(final) == 0 {
		return 0
	}

	// remove decls from their original blocks, prepend to module scope
	for _, h := range final {
		h.fnode["__c10_rm"] = BoolValue(true)
	}
	c10SweepMarked(prog)
	front := make([]Value, 0, len(final)+len(*exprsV))
	for _, h := range final {
		front = append(front, h.fnode)
	}
	front = append(front, *exprsV...)
	*exprsV = front
	return len(final)
}

// c10WalkScope descends v, collecting nested named fn candidates that are
// direct children of a block's exprs list. enc == nil means module scope.
func c10WalkScope(v Value, enc map[string]bool, modNames map[string]bool, out *[]c10Cand) {
	o, t := c10Node(v)
	if o == nil {
		return
	}
	switch t {
	case "block":
		exprsV, ok := o["exprs"].(*ListValue)
		if !ok {
			return
		}
		for _, e := range *exprsV {
			eo, et := c10Node(e)
			if eo == nil {
				continue
			}
			switch et {
			case "function":
				if name := c10Str(eo["name"]); name != "" && enc != nil {
					*out = append(*out, c10Cand{
						fnode: eo,
						name:  name,
						own:   c10FnBindings(eo),
						enc:   enc,
						body:  eo["body"],
					})
				}
				// descend regardless: non-eligible named fns may still
				// contain hoistable nested-nested fns
				c10WalkScope(e, c10Enter(enc, c10FnBindings(eo)), modNames, out)
			case "class":
				// class bodies own their scope; never hoisted out of them
			default:
				c10WalkScope(e, enc, modNames, out)
			}
		}
	case "function":
		c10WalkScope(o["body"], c10Enter(enc, c10FnBindings(o)), modNames, out)
	case "class":
		// skip
	default:
		for _, ch := range c10Children(o) {
			c10WalkScope(ch, enc, modNames, out)
		}
	}
}

// c10Enter returns enc ∪ own (nil enc at module level).
func c10Enter(enc, own map[string]bool) map[string]bool {
	if enc == nil {
		if len(own) == 0 {
			return nil
		}
		enc = map[string]bool{}
	}
	m := make(map[string]bool, len(enc)+len(own))
	for k := range enc {
		m[k] = true
	}
	for k := range own {
		m[k] = true
	}
	return m
}

// c10PatternNames adds every identifier bound by a destructuring pattern
// ({k: a} := ..., [a, b] := ...) to names.
func c10PatternNames(pat ObjectValue, names map[string]bool) {
	t, _ := pat["type"].(AtomValue)
	switch string(t) {
	case "identifier":
		if n := c10Str(pat["val"]); n != "" && n != "_" {
			names[n] = true
		}
	case "object":
		if entries, ok := pat["entries"].(*ListValue); ok {
			for _, e := range *entries {
				if eo, ok := e.(ObjectValue); ok {
					if v, ok := eo["val"].(ObjectValue); ok {
						c10PatternNames(v, names)
					}
				}
			}
		}
	case "list":
		if elems, ok := pat["elems"].(*ListValue); ok {
			for _, e := range *elems {
				if eo, ok := e.(ObjectValue); ok {
					c10PatternNames(eo, names)
				}
			}
		}
	}
}

// c10ModuleNames collects module-scope names: top-level named fn/class decls
// and assignment-LHS names, including destructured imports
// ({map: map} := import('std')).
func c10ModuleNames(exprsV *ListValue) map[string]bool {
	names := map[string]bool{}
	for _, e := range *exprsV {
		o, t := c10Node(e)
		if o == nil {
			continue
		}
		switch t {
		case "function", "class":
			if n := c10Str(o["name"]); n != "" {
				names[n] = true
			}
		case "assignment":
			if pat, _ := c10Node(o["left"]); pat != nil {
				c10PatternNames(pat, names)
			}
		}
	}
	return names
}

// c10CollectWrites records every identifier-LHS assignment name in the
// module (:= and <- alike, any depth, classes skipped).
func c10CollectWrites(v Value, writes map[string]bool) {
	o, t := c10Node(v)
	if o == nil {
		return
	}
	if t == "class" {
		return
	}
	if t == "assignment" {
		if id, _ := c10Node(o["left"]); id != nil {
			if t2, _ := id["type"].(AtomValue); string(t2) == "identifier" {
				if n := c10Str(id["val"]); n != "" && n != "_" {
					writes[n] = true
				}
			}
		}
	}
	for _, ch := range c10Children(o) {
		c10CollectWrites(ch, writes)
	}
}

// c10FnBindings returns the candidate's own scope: params, restArg, and
// every :=-declared identifier in its body (Oak locals are fn-scoped).
// Nested fn decls are NOT bindings here — sibling references are resolved
// through the hoist fixpoint instead.
func c10FnBindings(fnode ObjectValue) map[string]bool {
	b := map[string]bool{}
	if argsV, ok := fnode["args"].(*ListValue); ok {
		for _, a := range *argsV {
			if s := c10Str(a); s != "" && s != "_" {
				b[s] = true
			}
		}
	}
	if s := c10Str(fnode["restArg"]); s != "" && s != "_" {
		b[s] = true
	}
	c10CollectLocals(fnode["body"], b)
	return b
}

// c10CollectLocals walks v collecting :=-declared identifiers.
func c10CollectLocals(v Value, b map[string]bool) {
	o, t := c10Node(v)
	if o == nil {
		return
	}
	if t == "class" {
		return
	}
	if t == "assignment" {
		if lb, ok := o["local?"].(BoolValue); ok && bool(lb) {
			if id, _ := c10Node(o["left"]); id != nil {
				if t2, _ := id["type"].(AtomValue); string(t2) == "identifier" {
					if n := c10Str(id["val"]); n != "" && n != "_" {
						b[n] = true
					}
				}
			}
		}
	}
	for _, ch := range c10Children(o) {
		c10CollectLocals(ch, b)
	}
}

// c10HasInnerFn reports whether v contains any fn/class node at any depth.
func c10HasInnerFn(v Value) bool {
	o, t := c10Node(v)
	if o == nil {
		return false
	}
	if t == "function" || t == "class" {
		return true
	}
	for _, ch := range c10Children(o) {
		if c10HasInnerFn(ch) {
			return true
		}
	}
	return false
}

// c10LocalShadowsEnc reports whether a := local of the candidate (not a
// param) re-binds a name of an enclosing fn. Oak resolves such a name to
// the ENCLOSING binding until the local := runs (`x := x + 10`), so the
// body depends on the enclosing scope even though every reference looks
// local. Conservative: any such shadow keeps the fn a closure.
func c10LocalShadowsEnc(h c10Cand) bool {
	params := map[string]bool{}
	if al, ok := h.fnode["args"].(*ListValue); ok {
		for _, a := range *al {
			params[c10Str(a)] = true
		}
	}
	params[c10Str(h.fnode["restArg"])] = true
	for n := range h.own {
		if h.enc[n] && !params[n] {
			return true
		}
	}
	return false
}

// c10FreeHit reports whether v references an identifier bound in an
// enclosing fn (own params/locals win first). Self-name refs are exempt:
// they resolve to the module registration after the hoist.
func c10FreeHit(v Value, own, enc map[string]bool, self string) bool {
	o, t := c10Node(v)
	if o == nil {
		return false
	}
	if t == "identifier" {
		n := c10Str(o["val"])
		if n == "" || n == "_" || n == self {
			return false
		}
		if own[n] {
			return false
		}
		return enc[n]
	}
	for _, ch := range c10Children(o) {
		if c10FreeHit(ch, own, enc, self) {
			return true
		}
	}
	return false
}

// c10UnresolvedHit reports whether v references an identifier that would
// dangle at module scope: not own/enclosing/module/builtin and not the name
// of another candidate that is being hoisted in the same round.
func c10UnresolvedHit(v Value, own, enc map[string]bool, self string, modNames, kept map[string]bool) bool {
	o, t := c10Node(v)
	if o == nil {
		return false
	}
	if t == "identifier" {
		n := c10Str(o["val"])
		if n == "" || n == "_" || n == self {
			return false
		}
		if own[n] || enc[n] || modNames[n] || kept[n] || c10Builtins[n] {
			return false
		}
		return true
	}
	for _, ch := range c10Children(o) {
		if c10UnresolvedHit(ch, own, enc, self, modNames, kept) {
			return true
		}
	}
	return false
}

// c10SweepMarked removes __c10_rm-marked fnodes from every block exprs list
// in the tree (single-owner in-place filter).
func c10SweepMarked(v Value) {
	o, t := c10Node(v)
	if o == nil {
		return
	}
	if t == "block" {
		if exprsV, ok := o["exprs"].(*ListValue); ok {
			old := *exprsV
			n := 0
			for _, e := range old {
				rm := false
				if eo, ok2 := e.(ObjectValue); ok2 {
					if b, ok3 := eo["__c10_rm"].(BoolValue); ok3 && bool(b) {
						delete(eo, "__c10_rm")
						rm = true
					}
				}
				if !rm {
					old[n] = e
					n++
				}
			}
			if n != len(old) {
				*exprsV = old[:n]
			}
		}
	}
	for _, ch := range c10Children(o) {
		c10SweepMarked(ch)
	}
}
