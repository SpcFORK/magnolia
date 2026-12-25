/* magnolia build --web */"use strict";{

// module system
const __Oak_Modules = {};
let __Oak_Import_Aliases;
function __oak_modularize(name, fn) {
	__Oak_Modules[name] = fn;
}
function __oak_module_import(name) {
	if (typeof __Oak_Modules[name] === 'object') return __Oak_Modules[name];
	// VFS-first: check virtual file system for overrides or dynamically created files
	const __vfs = typeof __oak_get_vfs === 'function' ? __oak_get_vfs() : null;
	if (__vfs && typeof __vfs.readFile === 'function') {
		const __exts = ['', '.oak', '.ok', '.mag', '.mg'];
		for (let __i = 0; __i < __exts.length; __i++) {
			const __c = __vfs.readFile(name + __exts[__i]);
			if (__c != null) {
				const __src = (typeof __c === 'object' && typeof __c.valueOf === 'function')
					? __c.valueOf() : String(__c);
				__Oak_Modules[name] = {};
				// attempt eval as pre-transpiled JS module (expression or factory)
				try {
					const __evald = new Function("return (" + __src + ")")();
					if (typeof __evald === 'function') {
						const __mod = __evald();
						if (__mod != null && typeof __mod === 'object') return __Oak_Modules[name] = __mod;
					} else if (__evald != null && typeof __evald === 'object') {
						return __Oak_Modules[name] = __evald;
					}
				} catch (__e) {}
				// attempt JSON parse for data files
				try {
					const __json = JSON.parse(__src);
					if (__json != null && typeof __json === 'object') return __Oak_Modules[name] = __json;
				} catch (__e) {}
				// fallback: expose raw source content
				return __Oak_Modules[name] = { __source: __as_oak_string(__src) };
			}
		}
	}
	const module = __Oak_Modules[name] || __Oak_Modules[__Oak_Import_Aliases[name]];
	if (module) {
		__Oak_Modules[name] = {}; // break circular imports
		const exported = module();
		// Native std exposes these builtins through its imported environment.
		// JS modules otherwise expose only locally declared bindings, so
		// std.keys / std.len are missing in a self-hosted web builder.
		// std.oak re-binds every builtin it captures (string := ..., int := ...)
		// but the JS module wrapper keeps builtin names out of its export
		// object; without them `{ string: string } := import('std')`
		// destructured undefined -- and, as an undeclared name, clobbered the
		// GLOBAL string() for every module (TypeError: string is not a function).
		if (String(name) === 'std' && exported != null) {
			if (exported.keys == null) exported.keys = keys;
			if (exported.len == null) exported.len = len;
			if (exported.string == null) exported.string = string;
			if (exported.int == null) exported.int = int;
			if (exported.float == null) exported.float = float;
			if (exported.type == null) exported.type = type;
			if (exported.char == null) exported.char = char;
			if (exported.codepoint == null) exported.codepoint = codepoint;
			if (exported.bits == null) exported.bits = bits;
			if (exported.rand == null) exported.rand = rand;
			if (exported.time == null) exported.time = time;
			if (exported.wait == null) exported.wait = wait;
			if (exported.sin == null) exported.sin = sin;
			if (exported.cos == null) exported.cos = cos;
		}
		return __Oak_Modules[name] = exported;
	} else {
		throw new Error(`Could not import Oak module "${name}" at runtime`);
	}
}

// language primitives
let __oak_empty_assgn_tgt;
// Oak has no JS receiver binding; the web backend lowers the Oak
// identifier `this` to __oak_js_this, which must always be defined.
// `undefined` mirrors strict-mode JS top level and plain calls.
let __oak_js_this = undefined;
// `=`: identity for lists and objects, value equality otherwise (`==` and
// match arms use the deep __oak_eq). Same rule as the native engine.
function __oak_is_composite(x) {
	return x !== null && typeof x === 'object' && !x.__mark_oak_string &&
		!(x instanceof __Oak_Pointer) && !(x instanceof __Oak_Buf);
}
function __oak_ideq(a, b) {
	if (a === b || a === __Oak_Empty || b === __Oak_Empty) return true;
	if (__oak_is_composite(a) || __oak_is_composite(b)) return false;
	return __oak_eq(a, b);
}
function __oak_eq(a, b) {
	if (a === __Oak_Empty || b === __Oak_Empty) return true;

	// match either null or undefined to compare correctly against undefined ?s
	// appearing in places like optional arguments
	if (a == null && b == null) return true;
	if (a == null || b == null) return false;

	// match all other types that can be compared cheaply (without function
	// calls for type coercion or recursive descent)
	if (typeof a === 'boolean' || typeof a === 'number' ||
		typeof a === 'symbol' || typeof a === 'function') {
		return a === b || (b instanceof __Oak_Pointer && a === b._addr);
	}
	if (a instanceof __Oak_Pointer) {
		return (typeof b === 'number' || b instanceof __Oak_Pointer) && a._addr === +b;
	}
	if (a instanceof __Oak_Buf || b instanceof __Oak_Buf) {
		if (!(a instanceof __Oak_Buf && b instanceof __Oak_Buf) || a.data.length !== b.data.length) return false;
		for (let i = 0; i < a.data.length; i++) if (a.data[i] !== b.data[i]) return false;
		return true;
	}

	// string equality check
	a = __as_oak_string(a);
	b = __as_oak_string(b);
	if (typeof a !== typeof b) return false;
	if (__is_oak_string(a) && __is_oak_string(b)) {
		return a.valueOf() === b.valueOf();
	}

	// deep equality check for composite values
	if (len(a) !== len(b)) return false;
	for (const key of keys(a)) {
		if (!__oak_eq(a[key], b[key])) return false;
	}
	return true;
}
function __oak_acc(tgt, prop) {
	if (tgt == null) return null;
	return (__is_oak_string(tgt) ? __as_oak_string(tgt.valueOf()[prop]) : tgt[prop]) ?? null;
}
// Object keys that are Oak identifiers compile to mangled JS property
// names (build-ident formatIdent: ? -> __oak_qm, ! -> __oak_exclam,
// reserved words -> __oak_js_<word>, _ -> __oak_empty_ident), so {local?: 1}
// holds "local__oak_qm". Dynamic keys go through the same mapping on the
// way in (__oak_key_in) and keys()/printing map back (__oak_key_out), so
// o.(k), o.local? and keys(o) all agree on the Oak name.
const __Oak_JSReserved = new Set(['await', 'break', 'case', 'catch', 'class', 'const', 'continue', 'debugger', 'default', 'delete', 'do', 'else', 'enum', 'export', 'extends', 'false', 'finally', 'for', 'function', 'if', 'in', 'instanceof', 'let', 'new', 'null', 'return', 'super', 'switch', 'this', 'throw', 'true', 'try', 'typeof', 'var', 'void', 'while', 'with', 'yield']);
function __oak_key_in(k) {
	if (k === '_') return '__oak_empty_ident';
	if (__Oak_JSReserved.has(k)) return '__oak_js_' + k;
	if (k.indexOf('?') < 0 && k.indexOf('!') < 0) return k;
	return k.replace(/\?/g, '__oak_qm').replace(/!/g, '__oak_exclam');
}
function __oak_key_out(k) {
	if (typeof k !== 'string' || k.indexOf('__oak_') < 0) return k;
	if (k === '__oak_empty_ident') return '_';
	if (k.startsWith('__oak_js_') && __Oak_JSReserved.has(k.slice(9))) return k.slice(9);
	return k.replace(/__oak_qm/g, '?').replace(/__oak_exclam/g, '!');
}
function __oak_obj_key(x) {
	if (typeof x === 'symbol') return __oak_key_in(Symbol.keyFor(x));
	if (typeof x === 'string') return __oak_key_in(x);
	if (x != null && x.__mark_oak_string) return __oak_key_in(x.valueOf());
	return x;
}
// Oak ints are 64-bit; JS bitwise operators are 32-bit signed. Operands
// that fit in int32 give the same & | ^ result either way (sign extension
// commutes with them), so that stays the fast path; anything wider goes
// through BigInt and wraps to int64 like the native engine. Results past
// 2^53 still round to the nearest double: a JS number limit.
function __oak_bitwide(a, b, op) {
	if (typeof a !== "number" || typeof b !== "number" || !Number.isFinite(a) || !Number.isFinite(b)) {
		return op === 0 ? a & b : op === 1 ? a | b : a ^ b;
	}
	const x = BigInt(Math.trunc(a)), y = BigInt(Math.trunc(b));
	return Number(BigInt.asIntN(64, op === 0 ? x & y : op === 1 ? x | y : x ^ y));
}
function __oak_shl(a, b) {
	if (Number.isInteger(a) && Number.isInteger(b) && b >= 0) {
		if (b < 64) {
			const r = a * Math.pow(2, b);
			if (Number.isSafeInteger(r)) return r;
		}
		return Number(BigInt.asIntN(64, BigInt(a) << BigInt(Math.min(b, 64))));
	}
	return a << b;
}
function __oak_push(a, b) {
	if (typeof a === 'number' && typeof b === 'number') {
		return __oak_shl(a, b);
	}
	a = __as_oak_string(a);
	a.push(b);
	return a;
}
function __oak_and(a, b) {
	if (typeof a === 'boolean' && typeof b === 'boolean') {
		return a && b;
	}
	if (__is_oak_string(a) && __is_oak_string(b)) {
		const max = Math.max(a.length, b.length);
		const get = (s, i) => s.valueOf().charCodeAt(i) || 0;

		let res = '';
		for (let i = 0; i < max; i ++) {
			res += String.fromCharCode(get(a, i) & get(b, i));
		}
		return res;
	}
	return a === (a | 0) && b === (b | 0) ? a & b : __oak_bitwide(a, b, 0);
}
function __oak_or(a, b) {
	if (typeof a === 'boolean' && typeof b === 'boolean') {
		return a || b;
	}
	if (__is_oak_string(a) && __is_oak_string(b)) {
		const max = Math.max(a.length, b.length);
		const get = (s, i) => s.valueOf().charCodeAt(i) || 0;

		let res = '';
		for (let i = 0; i < max; i ++) {
			res += String.fromCharCode(get(a, i) | get(b, i));
		}
		return res;
	}
	return a === (a | 0) && b === (b | 0) ? a | b : __oak_bitwide(a, b, 1);
}
const __Oak_Empty = Symbol('__Oak_Empty');

// class identity support
function __is_oak_string(x) {
	if (x == null) return false;
	return x.__mark_oak_string;
}
function __as_oak_string(x) {
	if (typeof x === 'string') return __Oak_String(x);
	return x;
}
// coerce string-API arguments the way host JS does: Oak strings unwrap to
// their primitive, absent values become 'null'/'undefined', host values
// (RegExp, numbers, booleans) pass through for native ToString coercion
function __oak_str_arg(x) {
	if (x === undefined) return 'undefined';
	if (x === null) return 'null';
	if (__is_oak_string(x)) return x.valueOf();
	return x;
}
const { __Oak_String } = class __Oak_String_Instance {
	static __Oak_String = s => new __Oak_String_Instance(s);

	__mark_oak_string = true;
	constructor(s) {
		this._s = s;
		this.__mark_oak_string = true;
	}
	assign(i, slice) {
		if (i === this._s.length) return this._s += slice;
		return this._s = this._s.substr(0, i) + slice + this._s.substr(i + slice.length);
	}
	push(slice) {
		this._s += slice;
	}
	toString() {
		return this._s;
	}
	valueOf() {
		return this._s;
	}
	get length() {
		return this._s.length;
	}

	// Oak strings masquerade as host String for transpiled
	// `x.constructor === String` checks (named class expression name
	// is in scope in static blocks)
	static { __Oak_String_Instance.prototype.constructor = String; }

	// -- JS String API compatibility --
	// Transpiled JavaScript (e.g. jQuery) calls native string methods on
	// receivers that are actually Oak strings. Delegate to the wrapped
	// primitive; string results are wrapped back into Oak strings.
	toLowerCase() { return __Oak_String(this._s.toLowerCase()); }
	toUpperCase() { return __Oak_String(this._s.toUpperCase()); }
	trim() { return __Oak_String(this._s.trim()); }
	charAt(i) { return __Oak_String(this._s.charAt(i)); }
	charCodeAt(i) { return this._s.charCodeAt(i); }
	concat(...parts) { return __Oak_String(this._s.concat(...parts.map(p => __oak_str_arg(p)))); }
	slice(start, end) { return __Oak_String(this._s.slice(start, end)); }
	substring(a, b) { return __Oak_String(this._s.substring(a, b)); }
	substr(a, b) { return __Oak_String(this._s.substr(a, b)); }
	indexOf(part, from) { return this._s.indexOf(__oak_str_arg(part), from); }
	lastIndexOf(part, from) { return this._s.lastIndexOf(__oak_str_arg(part), from); }
	includes(part, from) { return this._s.includes(__oak_str_arg(part), from); }
	startsWith(part, from) { return this._s.startsWith(__oak_str_arg(part), from); }
	endsWith(part, len) { return this._s.endsWith(__oak_str_arg(part), len); }
	search(re) { return this._s.search(re); }
	split(sep, limit) {
		const s = sep === undefined ? undefined : __oak_str_arg(sep);
		return this._s.split(s, limit).map(__Oak_String);
	}
	match(re) { return this._s.match(re); }
	replace(search, replacement) {
		const s = typeof search === 'string' || search instanceof RegExp
			? search : __oak_str_arg(search);
		const rep = typeof replacement === 'function' ? replacement : __oak_str_arg(replacement);
		return __Oak_String(this._s.replace(s, rep));
	}
	replaceAll(search, replacement) {
		const s = typeof search === 'string' || search instanceof RegExp
			? search : __oak_str_arg(search);
		const rep = typeof replacement === 'function' ? replacement : __oak_str_arg(replacement);
		return __Oak_String(this._s.replaceAll(s, rep));
	}
}

// host constructors referenced by transpiled JS as free identifiers
// (String/Array/... constructor identity checks). Oak arrays ARE host arrays,
// Oak objects are host objects, Oak numbers/booleans are primitives; Oak
// strings masquerade as String (see __Oak_String_Instance above).
function __oak_resolve_trampoline(fn, ...args) {
	let rv = fn(...args);
	while (rv && rv.__is_oak_trampoline) {
		rv = rv.fn(...rv.args);
	}
	return rv;
}
function __oak_trampoline(fn, ...args) {
	return {
		__is_oak_trampoline: true,
		fn: fn,
		args: args,
	}
}

// env (builtin) functions

// reflection and types
const __Is_Oak_Node = typeof process === 'object';
const __Oak_Int_RE = /^[+-]?\d+$/;
// Pointers are boxed (native has a distinct PointerValue). They used to be
// plain numbers tracked in a global Set, so once ptr(5) existed every int 5
// in the program reported type() = :pointer. valueOf() keeps arithmetic and
// ordering working; equality with ints compares addresses like native Eq.
class __Oak_Pointer {
	constructor(a) { this._addr = a; }
	valueOf() { return this._addr; }
	toString() { return 'ptr(0x' + this._addr.toString(16) + ')'; }
}
function int(x) {
	x = __as_oak_string(x);
	if (x instanceof __Oak_Pointer) return x._addr;
	if (typeof x === 'number') {
		// Native Oak int converts floats with floor, including negative halves.
		return Math.floor(x);
	}
	if (__is_oak_string(x) && __Oak_Int_RE.test(x.valueOf())) {
		const i = Number(x.valueOf());
		if (isNaN(i)) return null;
		return i;
	}
	return null;
}
function float(x) {
	x = __as_oak_string(x);
	if (typeof x === 'number') return x;
	if (__is_oak_string(x)) {
		const f = parseFloat(x.valueOf());
		if (isNaN(f)) return null;
		return f;
	}
	return null;
}
function atom(x) {
	x = __as_oak_string(x);
	if (typeof x === 'symbol' && x !== __Oak_Empty) return x;
	if (__is_oak_string(x)) return Symbol.for(x.valueOf());
	return Symbol.for(string(x));
}
function string(x) {
	x = __as_oak_string(x);
	function display(x) {
		x = __as_oak_string(x);
		if (__is_oak_string(x)) {
			return "\'" + x.valueOf() + "\'";
		} else if (typeof x === 'symbol') {
			if (x === __Oak_Empty) return '_';
			return ':' + Symbol.keyFor(x);
		}
		return string(x);
	}
	if (x == null) {
		return '?';
	} else if (typeof x === 'number') {
		return x.toString();
	} else if (__is_oak_string(x)) {
		return x;
	} else if (x instanceof __Oak_Pointer || x instanceof __Oak_Buf) {
		return x.toString();
	} else if (typeof x === 'boolean') {
		return x.toString();
	} else if (typeof x === 'function') {
		return x.toString();
	} else if (typeof x === 'symbol') {
		if (x === __Oak_Empty) return '_';
		return Symbol.keyFor(x);
	} else if (Array.isArray(x)) {
		return '[' + x.map(display).join(', ') + ']';
	} else if (typeof x === 'object') {
		const entries = [];
		const names = Object.getOwnPropertyNames(x).map(k => [__oak_key_out(k), k]);
		names.sort((p, q) => p[0] < q[0] ? -1 : p[0] > q[0] ? 1 : 0);
		for (const [key, raw] of names) {
			entries.push(`${key}: ${display(x[raw])}`);
		}
		return '{' + entries.join(', ') + '}';
	}
	throw new Error('string() called on unknown type ' + x.toString());
}
function codepoint(c) {
	c = __as_oak_string(c);
	return c.valueOf().charCodeAt(0);
}
function char(n) {
	// Oak strings are byte strings: native clamps the code to 0..255
	n = Math.trunc(Number(n));
	return String.fromCharCode(n < 0 || n !== n ? 0 : n > 255 ? 255 : n);
}
function type(x) {
	x = __as_oak_string(x);
	if (x == null) {
		return Symbol.for('null');
	} else if (x instanceof __Oak_Pointer) {
		return Symbol.for('pointer');
	} else if (x instanceof __Oak_Buf) {
		return Symbol.for('buf');
	} else if (typeof x === 'number') {
		// Many discrete APIs check for :int, so we consider all integer
		// numbers :int and fall back to :float. This is not an airtight
		// solution, but works well enough and the alternative (tagged number
		// values/types) have poor perf tradeoffs.
		if (Number.isInteger(x)) return Symbol.for('int');
		return Symbol.for('float');
	} else if (__is_oak_string(x)) {
		return Symbol.for('string');
	} else if (typeof x === 'boolean') {
		return Symbol.for('bool');
	} else if (typeof x === 'symbol') {
		if (x === __Oak_Empty) return Symbol.for('empty');
		return Symbol.for('atom');
	} else if (typeof x === 'function') {
		return Symbol.for('function');
	} else if (Array.isArray(x)) {
		return Symbol.for('list');
	} else if (typeof x === 'object') {
		if (x != null && x.__oak_chan === true) return Symbol.for('channel');
		return Symbol.for('object');
	}
	throw new Error('type() called on unknown type ' + x.toString());
}
function len(x) {
	if (typeof x === 'string' || __is_oak_string(x) || Array.isArray(x)) {
		return x.length;
	} else if (typeof x === 'object' && x !== null) {
		return Object.getOwnPropertyNames(x).length;
	}
	throw new Error('len() takes a string or composite value, but got ' + string(x));
}
function keys(x) {
	if (Array.isArray(x)) {
		const k = [];
		for (let i = 0; i < x.length; i ++) k.push(i);
		return k;
	} else if (typeof x === 'object' && x !== null) {
		return Object.getOwnPropertyNames(x).map(k => __as_oak_string(__oak_key_out(k)));
	}
	throw new Error('keys() takes a composite value, but got ' + string(x).valueOf());
}
function values(x) {
	if (Array.isArray(x)) {
		return x.slice();
	} else if (typeof x === 'object' && x !== null) {
		return Object.getOwnPropertyNames(x).map(k => x[k]);
	}
	throw new Error('values() takes a composite value, but got ' + string(x).valueOf());
}
function name(x) {
	if (x == null) return Symbol.for('null');
	if (typeof x === 'symbol') return x;
	if (__is_oak_string(x)) return Symbol.for(x.valueOf());
	if (typeof x === 'function') {
		const n = x.name;
		return Symbol.for(n ?? '');
	}
	if (x instanceof __Oak_Pointer) {
		const nameVal = __Oak_NameRefs.get(x._addr);
		if (nameVal != null) return Symbol.for(nameVal);
	}
	if (typeof x === 'object' && x !== null && typeof x.constructor === 'function') {
		return Symbol.for(x.constructor.name || '');
	}
	return Symbol.for(string(x).valueOf());
}
function args() {
	if (__Is_Oak_Node) return process.argv.map(x => __as_oak_string(__oak_from_host_text(x)));
	return [__as_oak_string(__oak_from_host_text(window.location.href))];
}
function time() {
	return Date.now() / 1000;
}
function rand() {
	return Math.random();
}
function wait(duration, cb) {
	const ms = Math.max(0, Number(duration) * 1000 || 0);
	if (typeof cb === "function") {
		setTimeout(cb, ms);
		return null;
	}
	// native wait(d) with no callback blocks the caller for d seconds.
	// Atomics.wait is the blocking sleep (Node, workers); a browser main
	// thread forbids it, so fall back to a timed spin there.
	try {
		Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms);
	} catch (e) {
		const end = Date.now() + ms;
		while (Date.now() < end) {}
	}
	return null;
}
let __Oak_NextPtr = 4096;
const __Oak_MemoryRegions = new Map();
const __Oak_NameRefs = new Map();
const __Oak_NamePtrs = new Map();
function __oak_bytes_from_string(s) {
	s = __as_oak_string(s);
	if (!__is_oak_string(s)) return [];
	const out = [];
	const raw = s.valueOf();
	for (let i = 0; i < raw.length; i++) out.push(raw.charCodeAt(i) & 0xff);
	return out;
}
function __oak_alloc_region(bytes) {
	const base = __Oak_NextPtr;
	const size = Math.max(1, bytes.length);
	__Oak_NextPtr += size + 16;
	__Oak_MemoryRegions.set(base, bytes.slice());
	return new __Oak_Pointer(base);
}
function bits(x) {
	x = __as_oak_string(x);
	if (Array.isArray(x)) {
		let out = '';
		for (const val of x) {
			const n = int(val);
			if (n == null || n < 0 || n > 255) throw new Error('bits(list) expects byte values 0-255');
			out += String.fromCharCode(n);
		}
		return __as_oak_string(out);
	}
	if (__is_oak_string(x)) {
		const out = [];
		const raw = x.valueOf();
		for (let i = 0; i < raw.length; i++) out.push(raw.charCodeAt(i) & 0xff);
		return out;
	}
	throw new Error('bits() expects a list of bytes or a byte string');
}
function pointer(x) {
	x = __as_oak_string(x);
	if (typeof x === 'number') {
		if (x < 0) throw new Error('pointer() expects non-negative integer');
		return new __Oak_Pointer(x);
	}
	if (x instanceof __Oak_Pointer) return x;
	if (__is_oak_string(x)) {
		if (x.length === 0) return new __Oak_Pointer(0);
		return __oak_alloc_region(__oak_bytes_from_string(x));
	}
	if (typeof x === 'symbol' && x !== __Oak_Empty) {
		const atomName = Symbol.keyFor(x);
		if (!atomName) return new __Oak_Pointer(0);
		if (__Oak_NamePtrs.has(atomName)) return __Oak_NamePtrs.get(atomName);
		const bytes = __oak_bytes_from_string(__as_oak_string(atomName));
		const ptr = __oak_alloc_region(bytes);
		__Oak_NameRefs.set(ptr._addr, atomName);
		__Oak_NamePtrs.set(atomName, ptr);
		return ptr;
	}
	throw new Error('pointer() expects int, atom, or byte string');
}
let __Oak_FS;
function __oak_require_fs() {
	if (!__Is_Oak_Node) return null;
	if (!__Oak_FS) __Oak_FS = require("fs");
	return __Oak_FS;
}
function __oak_io_error(message) {
	return {
		type: Symbol.for("error"),
		error: __as_oak_string(String(message)),
	};
}
function __oak_to_string_value(x) {
	x = __as_oak_string(x);
	if (__is_oak_string(x)) return x.valueOf();
	if (x == null) return "";
	return String(x);
}
// Oak strings are byte strings (one char per byte, like native Go strings).
// __oak_utf8_decode: Oak UTF-8 byte string -> host (UTF-16) text.
// __oak_from_host_text: host text -> Oak UTF-8 byte string.
// Dependency-free (no TextEncoder/TextDecoder: absent in some worklet
// scopes). Malformed input decodes to U+FFFD like Go; lone surrogates encode
// as U+FFFD. Both were referenced (args/env/exec/utf16/input) but never
// defined, so every such call threw ReferenceError.
function __oak_from_host_text(s) {
	s = String(s ?? "");
	let out = "";
	for (let i = 0; i < s.length; i++) {
		let cp = s.charCodeAt(i);
		if (cp < 0x80) { out += String.fromCharCode(cp); continue; }
		if (cp >= 0xd800 && cp <= 0xdbff && i + 1 < s.length) {
			const lo = s.charCodeAt(i + 1);
			if (lo >= 0xdc00 && lo <= 0xdfff) { cp = 0x10000 + ((cp - 0xd800) << 10) + (lo - 0xdc00); i++; }
		}
		if (cp >= 0xd800 && cp <= 0xdfff) cp = 0xfffd;
		if (cp < 0x800) out += String.fromCharCode(0xc0 | (cp >> 6), 0x80 | (cp & 0x3f));
		else if (cp < 0x10000) out += String.fromCharCode(0xe0 | (cp >> 12), 0x80 | ((cp >> 6) & 0x3f), 0x80 | (cp & 0x3f));
		else out += String.fromCharCode(0xf0 | (cp >> 18), 0x80 | ((cp >> 12) & 0x3f), 0x80 | ((cp >> 6) & 0x3f), 0x80 | (cp & 0x3f));
	}
	return out;
}
// Interpret Oak UTF-8 bytes when passing a textual value to host APIs.
function __oak_to_event_data(s) {
	return {
		type: Symbol.for("data"),
		data: __as_oak_string(s ?? ""),
	};
}
function __oak_get_vfs() {
	if (typeof ___packed_vfs === "function") {
		return ___packed_vfs();
	}
	return null;
}

function input() {
	if (__Is_Oak_Node) {
		try {
			const fs = __oak_require_fs();
			const hostBuf = Buffer.alloc(4096);
			const count = fs.readSync(0, hostBuf, 0, hostBuf.length, null);
			if (count <= 0) return __oak_io_error("eof");
			return __oak_to_event_data(hostBuf.subarray(0, count).toString("latin1").replace(/[\r\n]+$/, ""));
		} catch (e) {
			return __oak_io_error("input() failed: " + e);
		}
	}
	if (typeof prompt === "function") {
		const value = prompt("");
		if (value == null) return __oak_io_error("eof");
		return __oak_to_event_data(__oak_from_host_text(value));
	}
	return __oak_io_error("input() unavailable in this runtime");
}
function print(s) {
	s = __as_oak_string(s);
	const raw = string(s).toString();
	if (__Is_Oak_Node) {
		// Oak strings are bytes; Node's default UTF-8 string write would
		// re-encode each high byte, corrupting both text and binary output.
		process.stdout.write(Buffer.from(raw, "latin1"));
	} else {
		// Browser consoles display Unicode, while Oak text contains UTF-8
		// bytes. Decode for presentation only; retain original bytes in Oak.
		const bytes = Uint8Array.from(raw, c => c.charCodeAt(0) & 0xff);
		console.log(typeof TextDecoder === "function" ? new TextDecoder().decode(bytes) : raw);
	}
	return s.length;
}
function sin(n) {
	return Math.sin(n);
}
function cos(n) {
	return Math.cos(n);
}
class __Oak_Buf {
	constructor(n) { this.data = new Uint8Array(n); }
	toString() { return 'buf(' + this.data.length + ')'; }
}
function buf(n) {
	n = int(n);
	if (n == null || n < 0) throw new Error("buf size must be a non-negative int, got " + string(arguments[0]));
	return new __Oak_Buf(n);
}
let __Oak_VFS_Root = null;

function __Oak_VFS_init() {
	if (__Oak_VFS_Root) return;
	__Oak_VFS_Root = { type: "dir", children: new Map(), mod: 0 };
	__Oak_VFS_mkdir_node(__Oak_VFS_Root, ["tmp", "etc", "var", "home", "root", "lib", "usr", "bin", "sbin", "opt", "srv", "mnt"]);
}

function __Oak_VFS_split(path) {
	const raw = __oak_to_string_value(path);
	const norm = raw.replace(/\\/g, "/");
	return norm.split("/").filter(p => p !== "" && p !== ".");
}

function __Oak_VFS_resolve(parts) {
	if (!__Oak_VFS_Root) return null;
	let node = __Oak_VFS_Root;
	for (const part of parts) {
		if (node.type !== "dir") return null;
		const child = node.children.get(part);
		if (child == null) return null;
		node = child;
	}
	return node;
}

function __Oak_VFS_mkdir_node(parent, parts) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	let node = parent;
	for (const part of parts) {
		if (node.type !== "dir") return false;
		let child = node.children.get(part);
		if (child == null) {
			child = { type: "dir", children: new Map(), mod: 0 };
			node.children.set(part, child);
		}
		node = child;
	}
	return true;
}

function __Oak_VFS_mkdir(path) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const parts = __Oak_VFS_split(path);
	if (parts.length === 0) return true;
	const parentParts = parts.slice(0, -1);
	const leaf = parts[parts.length - 1];
	let node = __Oak_VFS_Root;
	for (const part of parentParts) {
		if (node.type !== "dir") return false;
		const child = node.children.get(part);
		if (child == null) {
			child = { type: "dir", children: new Map(), mod: 0 };
			node.children.set(part, child);
		}
		node = child;
	}
	if (node.type !== "dir") return false;
	if (!node.children.has(leaf)) {
		node.children.set(leaf, { type: "dir", children: new Map(), mod: 0 });
	}
	return true;
}

function __Oak_VFS_writeFile(path, content) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const parts = __Oak_VFS_split(path);
	if (parts.length === 0) return false;
	const leaf = parts.pop();
	let node = __Oak_VFS_Root;
	for (const part of parts) {
		if (node.type !== "dir") {
			node = { type: "dir", children: new Map(), mod: 0 };
			// replace non-dir with dir
			node.children = new Map();
			// re-parent: find parent and replace
			break;
		}
		let child = node.children.get(part);
		if (child == null) {
			child = { type: "dir", children: new Map(), mod: 0 };
			node.children.set(part, child);
		}
		node = child;
	}
	node.children.set(leaf, { type: "file", content: __oak_to_string_value(content), mod: 0 });
	return true;
}

function __Oak_VFS_readFile(path) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const parts = __Oak_VFS_split(path);
	const node = __Oak_VFS_resolve(parts);
	if (node == null || node.type !== "file") return null;
	return node.content;
}

function __Oak_VFS_delete(path) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const parts = __Oak_VFS_split(path);
	if (parts.length === 0) return false;
	const leaf = parts.pop();
	const parent = __Oak_VFS_resolve(parts);
	if (parent == null || parent.type !== "dir") return false;
	return parent.children.delete(leaf);
}

function __Oak_VFS_listFiles() {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const out = [];
	const walk = (node, prefix) => {
		for (const [name, child] of node.children.entries()) {
			const full = prefix + name;
			if (child.type === "dir") {
				out.push(full + "/");
				walk(child, full + "/");
			} else {
				out.push(full);
			}
		}
	};
	walk(__Oak_VFS_Root, "");
	return out;
}

function __Oak_VFS_stat(path) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	const parts = __Oak_VFS_split(path);
	const node = __Oak_VFS_resolve(parts);
	if (node == null) return null;
	return {
		name: parts.length > 0 ? parts[parts.length - 1] : "/",
		size: node.type === "file" ? node.content.length : 0,
		dir: node.type === "dir",
		mod: node.mod,
	};
}

function __Oak_VFS_exists(path) {
	if (!__Oak_VFS_Root) __Oak_VFS_init();
	return __Oak_VFS_resolve(__Oak_VFS_split(path)) != null;
}

function ___packed_vfs() {
	// Return a virtual filesystem for browser/web environments.
	// On Node.js, the host may override this with a real packed VFS.
	if (__Is_Oak_Node) return null;
	__Oak_VFS_init();
	return {
		listFiles: () => __Oak_VFS_listFiles(),
		statFile: (p) => __Oak_VFS_stat(p),
		readFile: (p) => __Oak_VFS_readFile(p),
		writeFile: (p, c) => __Oak_VFS_writeFile(p, c),
		deleteFile: (p) => __Oak_VFS_delete(p),
		mkdirFile: (p) => __Oak_VFS_mkdir(p),
		existsFile: (p) => __Oak_VFS_exists(p),
	};
}

// native string accelerators -- JS twins of the Go ___s_* builtins that
// lib/str.oak and lib/std.oak probe with default(___s_x, ?). Without these
// declarations the probe itself threw ReferenceError on the web backend
// (std.slice / str.indexOf / split / replace on any string). Oak strings are
// byte strings: one JS code unit per byte, so native String ops match the
// Go implementations byte for byte.
function __oak_s(x) {
	if (__is_oak_string(x)) return x._s;
	if (typeof x === 'string') return x;
	throw new Error('___s_* argument is not a string');
}
function ___s_indexof(s, sub) { return __oak_s(s).indexOf(__oak_s(sub)); }
function ___s_contains(s, sub) { return __oak_s(s).includes(__oak_s(sub)); }
function ___s_slice(s, i, j) {
	const str = __oak_s(s);
	let a = Number.isInteger(i) ? i : 0;
	let b = Number.isInteger(j) ? j : str.length;
	if (a < 0) a = 0;
	if (b > str.length) b = str.length;
	return __Oak_String(a >= b ? '' : str.substring(a, b));
}
function ___s_replace(s, old, nw) {
	const str = __oak_s(s), o = __oak_s(old);
	if (o === '') return __Oak_String(str);
	return __Oak_String(str.split(o).join(__oak_s(nw)));
}
function ___s_split(s, sep) {
	const str = __oak_s(s), sp = __oak_s(sep);
	if (sp !== '') return str.split(sp).map(__Oak_String);
	// per-codepoint like the Go native: group UTF-8 byte sequences
	const out = [];
	for (let i = 0; i < str.length;) {
		const b = str.charCodeAt(i);
		const n = b < 0x80 ? 1 : (b >> 5) === 6 ? 2 : (b >> 4) === 14 ? 3 : (b >> 3) === 30 ? 4 : 1;
		out.push(__Oak_String(str.substr(i, n)));
		i += n;
	}
	return out;
}
// native fast path for lib/sort.oak sort!: stable in-place sort of xs by
// a parallel key list when every key is a number or every key a string;
// otherwise null so the Oak quicksort keeps the language semantics
function ___sort_by(xs, keys) {
	if (!Array.isArray(xs) || !Array.isArray(keys) || xs.length !== keys.length) return null;
	const n = keys.length;
	if (n < 2) return xs;
	const num = typeof keys[0] === 'number';
	const ks = new Array(n);
	for (let i = 0; i < n; i++) {
		const k = keys[i];
		if (num) { if (typeof k !== 'number' || k !== k) return null; ks[i] = k; }
		else if (__is_oak_string(k)) ks[i] = __oak_s(k);
		else return null;
	}
	const perm = new Array(n);
	for (let i = 0; i < n; i++) perm[i] = i;
	perm.sort((a, b) => ks[a] < ks[b] ? -1 : ks[b] < ks[a] ? 1 : a - b);
	const sx = perm.map(j => xs[j]);
	const sk = perm.map(j => keys[j]);
	for (let i = 0; i < n; i++) xs[i] = sx[i];
	if (keys !== xs) for (let i = 0; i < n; i++) keys[i] = sk[i];
	return xs;
}
function ___s_join(xs, sep) {
	const sp = sep == null ? '' : __oak_s(sep);
	return __Oak_String(xs.map(__oak_s).join(sp));
}
function __oak_js_new(Constructor, ...args) {
	return new Constructor(...args);
}
var __oak_builtin_bits = bits;
var __oak_builtin_char = char;
var __oak_builtin_codepoint = codepoint;
var __oak_builtin_cos = cos;
var __oak_builtin_float = float;
var __oak_builtin_int = int;
var __oak_builtin_keys = keys;
var __oak_builtin_len = len;
var __oak_builtin_rand = rand;
var __oak_builtin_sin = sin;
var __oak_builtin_string = string;
var __oak_builtin_time = time;
var __oak_builtin_type = type;
var __oak_builtin_wait = wait;

(__oak_modularize(__Oak_String('/home/user/magnolia/www/src/highlight.js.oak'),function _(){return ((Form,SubmitButton,URLInput,cut,fmt,inputURLToProxyPath,join,map,slice,split,take,trimStart)=>(({map,take,slice}=__oak_module_import(__Oak_String('std'))),({cut,join,split,trimStart}=__oak_module_import(__Oak_String('str'))),(fmt=__oak_module_import(__Oak_String('fmt'))),(Form=((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.querySelector)(__Oak_String('form')))))(document,__oak_js_this)),(URLInput=((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.querySelector)(__Oak_String('input')))))(document,__oak_js_this)),(SubmitButton=((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.querySelector)(__Oak_String('form button')))))(document,__oak_js_this)),inputURLToProxyPath=function inputURLToProxyPath(url=null){return ((parts)=>((parts=split(trimStart(url,__Oak_String('https://')),__Oak_String('/'))),(__oak_eq(take(parts,4),[__Oak_String('github.com'),__Oak_Empty,__Oak_Empty,__Oak_String('blob')])?((branchAndFilePath,endOffset,hash,proxyPath,repo,startOffset,user)=>(([__oak_empty_assgn_tgt=null,user=null,repo=null]=parts),(branchAndFilePath=join(slice(parts,4),__Oak_String('/'))),([branchAndFilePath=null,hash=null]=cut(branchAndFilePath,__Oak_String('#'))),([startOffset=null,endOffset=null]=map(split(hash,__Oak_String('-')),function _(s=null){let lineNo;return ((__oak_cond)=>(__oak_cond)===true?lineNo:null)((__oak_left=>__oak_left===false?false:__oak_and(__oak_left,!__oak_eq(null,(lineNo=int(slice(s,1))))))(__oak_ideq(__oak_acc(s,0),__Oak_String('L'))))})),(proxyPath=((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.format)(__Oak_String('/highlight/https://raw.githubusercontent.com/{{ user }}/{{ repo }}/{{ branchAndFilePath }}'),({user,repo,branchAndFilePath})))))(fmt,__oak_js_this)),(((__oak_left=>__oak_left===false?false:__oak_and(__oak_left,!__oak_eq(endOffset,null)))(!__oak_eq(startOffset,null)))===true?__as_oak_string(proxyPath+((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.format)(__Oak_String('?start={{0}}&end={{1}}'),startOffset,endOffset))))(fmt,__oak_js_this)):proxyPath)))():__as_oak_string(__Oak_String('/highlight/')+url))))()},((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.addEventListener)(__Oak_String('submit'),function _(evt=null){return (((__oak_recv,__oak_saved)=>((__oak_js_this=__oak_recv),((__oak_ret)=>((__oak_js_this=__oak_saved),__oak_ret))((__oak_recv.preventDefault)())))(evt,__oak_js_this),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign(href,__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt.href)=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt.href):(__oak_assgn_tgt.href)=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string((window.location??null)),inputURLToProxyPath((URLInput.value??null))))}))))(Form,__oak_js_this),({Form,SubmitButton,URLInput,cut,fmt,inputURLToProxyPath,join,map,slice,split,take,trimStart})))()}),__oak_modularize(__Oak_String('fmt'),function _(){return ((__oak_js_default,format,printf,println)=>(({println,__oak_js_default}=__oak_module_import(__Oak_String('std'))),format=function format(raw=null,...values){return ((buf,key,sub,value,which)=>((which=0),(key=__Oak_String('')),(buf=__Oak_String('')),(value=__oak_js_default(__oak_acc(values,0),({}))),sub=function sub(idx=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(idx=null){return (((idx<len(raw)))===true?((c)=>((c=__oak_acc(raw,__oak_obj_key((idx)))),((__oak_cond)=>__oak_eq(__oak_cond,0)?(__oak_eq(c,__Oak_String('{'))?(which=1):__oak_push(buf,c)):__oak_eq(__oak_cond,1)?(__oak_eq(c,__Oak_String('{'))?(which=2):(__oak_push(buf,__as_oak_string(__Oak_String('{')+c)),(which=0))):__oak_eq(__oak_cond,2)?((__oak_cond)=>__oak_eq(__oak_cond,__Oak_String('}'))?((index)=>((index=int(key)),__oak_push(buf,string(((__oak_cond)=>__oak_eq(__oak_cond,__oak_ideq(key,__Oak_String('')))?__Oak_String(''):__oak_eq(__oak_cond,__oak_ideq(index,null))?__oak_acc(value,__oak_obj_key((key))):__oak_acc(values,__oak_obj_key((index))))(true))),(key=__Oak_String('')),(which=3)))():__oak_eq(__oak_cond,__Oak_String(' '))?null:__oak_eq(__oak_cond,__Oak_String('\t'))?null:(key=__as_oak_string(key+c)))(c):__oak_eq(__oak_cond,3)?((__oak_cond)=>__oak_eq(__oak_cond,__Oak_String('}'))?(which=0):null)(c):null)(which),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(idx+1))))():buf)}),__oak_resolve_trampoline(__oak_trampolined_sub,idx)))()},sub(0)))()},printf=function printf(raw=null,...values){return println(format(raw,...values))},({__oak_js_default,format,printf,println})))()}),__oak_modularize(__Oak_String('std'),function _(){return ((__std_builtin_bits,__std_builtin_char,__std_builtin_codepoint,__std_builtin_cos,__std_builtin_float,__std_builtin_int,__std_builtin_keys,__std_builtin_len,__std_builtin_rand,__std_builtin_sin,__std_builtin_string,__std_builtin_time,__std_builtin_type,__std_builtin_wait,_asPredicate,_baseIterator,_excludeSeq,_filterObject,_filterSeq,_hToN,_nToH,_oakSlice,_quickSort,_separateSeq,allMatch,aloop,anyMatch,append,bits,char,chunk,clamp,clone,codepoint,compact,comparing,comparingDesc,constantly,contains__oak_qm,cos,count,debounce,__oak_js_default,distinct,drop,dropWhile,each,entries,error,every,exclude,filter,find,first,flatMap,flatten,float,fromEntries,fromHex,groupBy,identity,indexOf,int,is,join,keys,last,len,loop,map,merge,naturalOrder,noneMatch,nullsFirst,nullsLast,omit,once,parallel,partition,pick,println,rand,range,reduce,reverse,reverseOrder,rfind,rindexOf,separate,serial,sin,slice,some,sorted,stdin,string,take,takeLast,takeWhile,thenComparing,time,toHex,type,uniq,values,wait,window,zeros,zip)=>(identity=function identity(x=null){return x},is=function is(x=null){return function _(y=null){return __oak_ideq(x,y)}},constantly=function constantly(x=null){return function _(){return x}},_baseIterator=function _baseIterator(v=null){return ((__oak_cond)=>__oak_eq(__oak_cond,Symbol.for('string'))?__Oak_String(''):__oak_eq(__oak_cond,Symbol.for('list'))?[]:__oak_eq(__oak_cond,Symbol.for('object'))?({}):null)(type(v))},_asPredicate=function _asPredicate(pred=null){return ((__oak_cond)=>__oak_eq(__oak_cond,Symbol.for('atom'))?((prop)=>((prop=string(pred)),function _(x=null){return __oak_acc(x,__oak_obj_key((prop)))}))():__oak_eq(__oak_cond,Symbol.for('string'))?function _(x=null){return __oak_acc(x,__oak_obj_key((pred)))}:__oak_eq(__oak_cond,Symbol.for('int'))?function _(x=null){return __oak_acc(x,__oak_obj_key((pred)))}:pred)(type(pred))},__oak_js_default=function __oak_js_default(x=null,base=null){return (__oak_eq(x,null)?base:x)},(_nToH=__Oak_String('0123456789abcdef')),toHex=function toHex(n=null){return ((sub)=>(sub=function sub(p=null,acc=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(p=null,acc=null){return (((p<16))===true?__as_oak_string(__oak_acc(_nToH,__oak_obj_key((p)))+acc):__oak_trampoline(__oak_trampolined_sub,int((p/16)),__as_oak_string(__oak_acc(_nToH,__oak_obj_key(((p%16))))+acc)))}),__oak_resolve_trampoline(__oak_trampolined_sub,p,acc)))()},sub(int(n),__Oak_String(''))))()},(_hToN=({0:0,1:1,2:2,3:3,4:4,5:5,6:6,7:7,8:8,9:9,a:10,A:10,b:11,B:11,c:12,C:12,d:13,D:13,e:14,E:14,f:15,F:15})),fromHex=function fromHex(s=null){return ((sub)=>(sub=function sub(i=null,acc=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null,acc=null){let next;return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_ideq(i,len(s)))?acc:__oak_eq(__oak_cond,!__oak_eq(null,(next=__oak_acc(_hToN,__oak_obj_key((__oak_acc(s,__oak_obj_key((i)))))))))?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1),__as_oak_string((acc*16)+next)):null)(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i,acc)))()},sub(0,0)))()},clamp=function clamp(min=null,max=null,n=null,m=null){return ((hi,lo)=>((lo=(((n<min))===true?min:n)),(hi=(((m<min))===true?min:m)),(hi=(((hi>max))===true?max:hi)),(lo=(((lo>hi))===true?hi:lo)),[lo,hi]))()},slice=function slice(xs=null,min=null,max=null){return ((__oak_ideq(type(xs),Symbol.for('string')))===true?(__oak_eq(__oak_js_default(___s_slice,null),null)?_oakSlice(xs,min,max):___s_slice(xs,min,max)):_oakSlice(xs,min,max))},_oakSlice=function _oakSlice(xs=null,min=null,max=null){return ((sub)=>((min=__oak_js_default(min,0)),(max=__oak_js_default(max,len(xs))),([min=null,max=null]=clamp(0,len(xs),min,max)),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,max)?acc:__oak_trampoline(__oak_trampolined_sub,__oak_push(acc,__oak_acc(xs,__oak_obj_key((i)))),__as_oak_string(i+1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(_baseIterator(xs),min)))()},zeros=function zeros(n=null){return map(range(n),function _(__oak_empty_ident0=null){return 0})},clone=function clone(x=null){return ((__oak_cond)=>__oak_eq(__oak_cond,Symbol.for('string'))?__as_oak_string(__Oak_String('')+x):__oak_eq(__oak_cond,Symbol.for('list'))?slice(x):__oak_eq(__oak_cond,Symbol.for('object'))?reduce(keys(x),({}),function _(acc=null,key=null){return (((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((key),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((key))]):(__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(acc),__oak_acc(x,__oak_obj_key((key)))),acc)}):x)(type(x))},range=function range(start=null,end=null,step=null){return ((step=__oak_js_default(step,1)),((__oak_cond)=>(__oak_cond)===true?([start=null,end=null]=[0,start]):null)(__oak_ideq(end,null)),(__oak_eq(step,0)?[]:((list,sub)=>((list=[]),(((step>0))===true?sub=function sub(n=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(n=null){return (((n<end))===true?(__oak_push(list,n),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(n+step))):list)}),__oak_resolve_trampoline(__oak_trampolined_sub,n)))()}:sub=function sub(n=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(n=null){return (((n>end))===true?(__oak_push(list,n),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(n+step))):list)}),__oak_resolve_trampoline(__oak_trampolined_sub,n)))()}),sub(start)))()))},reverse=function reverse(xs=null){return ((sub)=>(sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (((i<0))===true?acc:__oak_trampoline(__oak_trampolined_sub,__oak_push(acc,__oak_acc(xs,__oak_obj_key((i)))),(i-1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(_baseIterator(xs),(len(xs)-1))))()},map=function map(xs=null,f=null){return ((sub)=>((f=_asPredicate(f)),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,len(xs))?acc:__oak_trampoline(__oak_trampolined_sub,__oak_push(acc,f(__oak_acc(xs,__oak_obj_key((i))),i)),__as_oak_string(i+1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(_baseIterator(xs),0)))()},each=function each(xs=null,f=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return (__oak_eq(i,len(xs))?null:(f(__oak_acc(xs,__oak_obj_key((i))),i),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1))))}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},_filterObject=function _filterObject(obj=null,f=null,keep=null){return reduce(keys(obj),({}),function _(acc=null,k=null){let v;return ((__oak_ideq(f((v=__oak_acc(obj,__oak_obj_key((k)))),k),keep))===true?((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((k),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((k))]):(__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(acc),v):acc)})},filter=function filter(xs=null,f=null){return (__oak_eq(type(xs),Symbol.for('object'))?_filterObject(xs,_asPredicate(f),true):_filterSeq(xs,f))},_filterSeq=function _filterSeq(xs=null,f=null){return ((sub)=>((f=_asPredicate(f)),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,len(xs))?acc:((x)=>(((__oak_cond)=>(__oak_cond)===true?__oak_push(acc,x):null)(f((x=__oak_acc(xs,__oak_obj_key((i)))),i)),__oak_trampoline(__oak_trampolined_sub,acc,__as_oak_string(i+1))))())}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(_baseIterator(xs),0)))()},exclude=function exclude(xs=null,f=null){return (__oak_eq(type(xs),Symbol.for('object'))?_filterObject(xs,_asPredicate(f),false):_excludeSeq(xs,f))},_excludeSeq=function _excludeSeq(xs=null,f=null){return ((sub)=>((f=_asPredicate(f)),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,len(xs))?acc:((x)=>(((__oak_cond)=>(__oak_cond)===true?__oak_push(acc,x):null)(!f((x=__oak_acc(xs,__oak_obj_key((i)))),i)),__oak_trampoline(__oak_trampolined_sub,acc,__as_oak_string(i+1))))())}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(_baseIterator(xs),0)))()},separate=function separate(xs=null,f=null){return (__oak_eq(type(xs),Symbol.for('object'))?((f=_asPredicate(f)),[_filterObject(xs,f,true),_filterObject(xs,f,false)]):_separateSeq(xs,f))},_separateSeq=function _separateSeq(xs=null,f=null){return ((sub)=>((f=_asPredicate(f)),sub=function sub(is=null,isnt=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(is=null,isnt=null,i=null){return (__oak_eq(i,len(xs))?[is,isnt]:((x)=>(((f((x=__oak_acc(xs,__oak_obj_key((i)))),i))===true?__oak_push(is,x):__oak_push(isnt,x)),__oak_trampoline(__oak_trampolined_sub,is,isnt,__as_oak_string(i+1))))())}),__oak_resolve_trampoline(__oak_trampolined_sub,is,isnt,i)))()},sub(_baseIterator(xs),_baseIterator(xs),0)))()},reduce=function reduce(xs=null,seed=null,f=null){return ((sub)=>(sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,len(xs))?acc:__oak_trampoline(__oak_trampolined_sub,f(acc,__oak_acc(xs,__oak_obj_key((i))),i),__as_oak_string(i+1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(seed,0)))()},flatten=function flatten(xs=null){return reduce(xs,[],append)},compact=function compact(xs=null){return filter(xs,function _(x=null){return !__oak_eq(x,null)})},some=function some(xs=null,pred=null){return ((pred=__oak_js_default(pred,identity)),reduce(xs,false,function _(acc=null,x=null,i=null){return (__oak_left=>__oak_left===true?true:__oak_or(__oak_left,pred(x,i)))(acc)}))},every=function every(xs=null,pred=null){return ((pred=__oak_js_default(pred,identity)),reduce(xs,true,function _(acc=null,x=null,i=null){return (__oak_left=>__oak_left===false?false:__oak_and(__oak_left,pred(x,i)))(acc)}))},append=function append(xs=null,ys=null){return reduce(ys,xs,function _(zs=null,y=null){return __oak_push(zs,y)})},join=function join(xs=null,ys=null){return append(clone(xs),ys)},zip=function zip(xs=null,ys=null,zipper=null){return ((max,sub)=>((zipper=__oak_js_default(zipper,function _(x=null,y=null){return [x,y]})),(max=(((len(xs)<len(ys)))===true?len(xs):len(ys))),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return (__oak_eq(i,max)?acc:__oak_trampoline(__oak_trampolined_sub,__oak_push(acc,zipper(__oak_acc(xs,__oak_obj_key((i))),__oak_acc(ys,__oak_obj_key((i))),i)),__as_oak_string(i+1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub([],0)))()},partition=function partition(xs=null,by=null){return ((__oak_cond)=>__oak_eq(__oak_cond,Symbol.for('int'))?reduce(xs,[],function _(acc=null,x=null,i=null){return (__oak_eq((i%by),0)?__oak_push(acc,[x]):(__oak_push(__oak_acc(acc,__oak_obj_key(((len(acc)-1)))),x),acc))}):__oak_eq(__oak_cond,Symbol.for('function'))?((last)=>((last=function _(){return null}),reduce(xs,[],function _(acc=null,x=null){return ((__oak_js_this)=>((__oak_eq((__oak_js_this=by(x)),last)?__oak_push(__oak_acc(acc,__oak_obj_key(((len(acc)-1)))),x):__oak_push(acc,[x])),(last=__oak_js_this),acc))()})))():null)(type(by))},uniq=function uniq(xs=null,pred=null){return ((last,sub,ys)=>((pred=__oak_js_default(pred,identity)),(ys=_baseIterator(xs)),(last=function _(){return null}),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){let p;let x;return (__oak_eq(i,len(xs))?ys:(__oak_eq((p=pred((x=__oak_acc(xs,__oak_obj_key((i)))))),last)?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)):(__oak_push(ys,x),(last=p),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)))))}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},first=function first(xs=null){return __oak_acc(xs,0)},last=function last(xs=null){return __oak_acc(xs,__oak_obj_key(((len(xs)-1))))},take=function take(xs=null,n=null){return slice(xs,0,n)},takeLast=function takeLast(xs=null,n=null){return slice(xs,(len(xs)-n))},find=function find(xs=null,pred=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq(i,len(xs)))?-1:__oak_eq(__oak_cond,pred(__oak_acc(xs,__oak_obj_key((i)))))?i:__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)))(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},rfind=function rfind(xs=null,pred=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq(i,-1))?-1:__oak_eq(__oak_cond,pred(__oak_acc(xs,__oak_obj_key((i)))))?i:__oak_trampoline(__oak_trampolined_sub,(i-1)))(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub((len(xs)-1))))()},indexOf=function indexOf(xs=null,x=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq(i,len(xs)))?-1:__oak_eq(__oak_cond,__oak_eq((__oak_acc(xs,__oak_obj_key((i)))),x))?i:__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)))(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},rindexOf=function rindexOf(xs=null,x=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq(i,-1))?-1:__oak_eq(__oak_cond,__oak_eq((__oak_acc(xs,__oak_obj_key((i)))),x))?i:__oak_trampoline(__oak_trampolined_sub,(i-1)))(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub((len(xs)-1))))()},contains__oak_qm=function contains__oak_qm(xs=null,x=null){return (indexOf(xs,x)>-1)},values=function values(obj=null){return map(keys(obj),function _(key=null){return __oak_acc(obj,__oak_obj_key((key)))})},entries=function entries(obj=null){return map(keys(obj),function _(key=null){return [key,__oak_acc(obj,__oak_obj_key((key)))]})},fromEntries=function fromEntries(entries=null){return reduce(entries,({}),function _(o=null,entry=null){return ((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((__oak_acc(entry,0)),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((__oak_acc(entry,0)))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((__oak_acc(entry,0)))]):(__oak_assgn_tgt[__oak_obj_key((__oak_acc(entry,0)))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(o),__oak_acc(entry,1))})},merge=function merge(...os){return (__oak_eq(len(os),0)?null:reduce(os,__oak_acc(os,0),function _(acc=null,o=null){return (reduce(keys(o),acc,function _(root=null,k=null){return ((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((k),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((k))]):(__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(root),__oak_acc(o,__oak_obj_key((k))))}))}))},omit=function omit(obj=null,...ks){return reduce(ks,clone(obj),function _(acc=null,k=null){return ((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((k),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((k))]):(__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(acc),__Oak_Empty)})},pick=function pick(obj=null,...ks){return reduce(ks,({}),function _(acc=null,k=null){return (__oak_eq(__oak_acc(obj,__oak_obj_key((k))),null)?acc:((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((k),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((k))]):(__oak_assgn_tgt[__oak_obj_key((k))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(acc),__oak_acc(obj,__oak_obj_key((k)))))})},once=function once(f=null){return ((called__oak_qm)=>((called__oak_qm=false),function _(...args){return ((__oak_cond)=>(__oak_cond)===true?((called__oak_qm=true),f(...args)):null)(!called__oak_qm)}))()},loop=function loop(max=null,f=null){return ((breaker,broken,ret,sub)=>(((__oak_cond)=>(__oak_cond)===true?([max=null,f=null]=[-1,max]):null)(__oak_ideq(type(max),Symbol.for('function'))),(max=__oak_js_default(max,-1)),(ret=null),(broken=false),breaker=function breaker(x=null){return ((ret=x),(broken=true))},sub=function sub(count=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(count=null){return ((__oak_cond)=>(__oak_cond)===true?(__oak_eq(true,broken)?ret:(f(count,breaker),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(count+1)))):null)(!__oak_eq(count,max))}),__oak_resolve_trampoline(__oak_trampolined_sub,count)))()},sub(0)))()},aloop=function aloop(max=null,f=null,done=null){return ((sub)=>(((__oak_cond)=>(__oak_cond)===true?([max=null,f=null,done=null]=[-1,max,f]):null)(__oak_ideq(type(max),Symbol.for('function'))),(max=__oak_js_default(max,-1)),(done=__oak_js_default(done,function _(){return null})),sub=function sub(count=null){return (__oak_eq(count,max)?done():f(count,function _(){return sub(__as_oak_string(count+1))},done))},sub(0)))()},serial=function serial(xs=null,f=null,done=null){return ((sub)=>((done=__oak_js_default(done,function _(){return null})),sub=function sub(i=null){return (__oak_eq(i,len(xs))?done():f(__oak_acc(xs,__oak_obj_key((i))),i,function _(){return sub(__as_oak_string(i+1))},done))},sub(0)))()},parallel=function parallel(xs=null,f=null,done=null){return ((broken__oak_qm,count)=>((done=__oak_js_default(done,function _(){return null})),(count=0),(broken__oak_qm=false),each(xs,function _(x=null,i=null){return (f(x,i,function _(){return ((__oak_cond)=>(__oak_cond)===true?((count=__as_oak_string(count+1)),((__oak_cond)=>(__oak_cond)===true?done():null)(__oak_ideq(count,len(xs)))):null)(!broken__oak_qm)},function _(){return ((broken__oak_qm=true),done())}))})))()},debounce=function debounce(duration=null,firstCall=null,f=null){return ((dargs,debounced,target,waiting__oak_qm)=>(((__oak_cond)=>(__oak_cond)===true?([firstCall=null,f=null]=[Symbol.for('trailing'),firstCall]):null)(__oak_ideq(f,null)),(dargs=null),(waiting__oak_qm=false),(target=(time()-duration)),debounced=function debounced(...args){return ((tcall)=>((tcall=time()),(dargs=args),((__oak_cond)=>(__oak_cond)===true?(((target<=tcall))===true?((target=__as_oak_string(tcall+duration)),((__oak_cond)=>__oak_eq(__oak_cond,Symbol.for('leading'))?f(...dargs):__oak_eq(__oak_cond,Symbol.for('trailing'))?((waiting__oak_qm=true),wait((target-time()),function _(){return ((waiting__oak_qm=false),f(...dargs))})):null)(firstCall)):((timeout)=>((waiting__oak_qm=true),(timeout=(target-tcall)),(target=__as_oak_string(target+duration)),wait(timeout,function _(){return ((waiting__oak_qm=false),f(...dargs))})))()):null)(!waiting__oak_qm)))()}))()},stdin=function stdin(){return ((file)=>((file=__Oak_String('')),loop(function _(__oak_empty_ident0=null,__oak_js_break=null){return ((evt)=>((evt=input()),__oak_push(file,(evt.data??null)),(__oak_eq((evt.type??null),Symbol.for('error'))?__oak_js_break(file):__oak_push(file,__Oak_String('\n')))))()})))()},println=function println(...xs){return (__oak_eq(len(xs),0)?print(__Oak_String('\n')):((out)=>((out=reduce(slice(xs,1),string(__oak_acc(xs,0)),function _(acc=null,x=null){return __as_oak_string(__as_oak_string(acc+__Oak_String(' '))+string(x))})),print(__as_oak_string(out+__Oak_String('\n')))))())},(__std_builtin_int=__oak_builtin_int),(__std_builtin_float=__oak_builtin_float),(__std_builtin_string=__oak_builtin_string),(__std_builtin_type=__oak_builtin_type),(__std_builtin_len=__oak_builtin_len),(__std_builtin_char=__oak_builtin_char),(__std_builtin_codepoint=__oak_builtin_codepoint),(__std_builtin_keys=__oak_builtin_keys),(__std_builtin_rand=__oak_builtin_rand),(__std_builtin_bits=__oak_builtin_bits),(__std_builtin_wait=__oak_builtin_wait),(__std_builtin_time=__oak_builtin_time),(int=__std_builtin_int),(float=__std_builtin_float),(string=__std_builtin_string),(type=__std_builtin_type),(len=__std_builtin_len),(char=__std_builtin_char),(codepoint=__std_builtin_codepoint),(keys=__std_builtin_keys),(bits=__std_builtin_bits),(rand=__std_builtin_rand),(time=__std_builtin_time),(wait=__std_builtin_wait),(__std_builtin_sin=__oak_builtin_sin),(__std_builtin_cos=__oak_builtin_cos),(sin=__std_builtin_sin),(cos=__std_builtin_cos),error=function error(message=null){return ({type:Symbol.for('error'),message})},flatMap=function flatMap(xs=null,f=null){return ((result)=>((result=[]),each(xs,function _(x=null){return (result=append(result,f(x)))}),result))()},groupBy=function groupBy(xs=null,f=null){return ((groups)=>((groups=({})),each(xs,function _(x=null){return ((key)=>((key=f(x)),((__oak_cond)=>(__oak_cond)===true?((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((key),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((key))]):(__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(groups),[]):null)(__oak_ideq(__oak_acc(groups,__oak_obj_key((key))),null)),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((key),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((key))]):(__oak_assgn_tgt[__oak_obj_key((key))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(groups),append(__oak_acc(groups,__oak_obj_key((key))),x))))()}),groups))()},distinct=function distinct(xs=null){return ((result,seen)=>((seen=[]),(result=[]),each(xs,function _(x=null){return ((__oak_cond)=>(__oak_cond)===true?((seen=append(seen,x)),(result=append(result,x))):null)(some(!seen,function _(s=null){return __oak_ideq(s,x)}))}),result))()},sorted=function sorted(xs=null,comparator=null){return ((fast,s)=>((s=clone(xs)),(fast=((__oak_cond)=>(__oak_cond)===true?___sort_by(s,s):null)((__oak_left=>__oak_left===false?false:__oak_and(__oak_left,!__oak_eq(__oak_js_default(___sort_by,null),null)))(__oak_ideq(comparator,null)))),((__oak_cond)=>(__oak_cond)===true?_quickSort(s,__oak_js_default(comparator,function _(a=null,b=null){return (a<b)}),0,(len(s)-1)):null)(__oak_ideq(fast,null)),s))()},drop=function drop(xs=null,n=null){return slice(xs,n)},dropWhile=function dropWhile(xs=null,pred=null){return ((sub)=>(sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return (((i<len(xs)))===true?(((pred(__oak_acc(xs,__oak_obj_key((i)))))===true?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)):slice(xs,i))):slice(xs,i))}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},takeWhile=function takeWhile(xs=null,pred=null){return ((sub)=>(sub=function sub(i=null){return (((i<len(xs)))===true?(((pred(__oak_acc(xs,__oak_obj_key((i)))))===true?append([__oak_acc(xs,__oak_obj_key((i)))],sub(__as_oak_string(i+1))):[])):[])},sub(0)))()},window=function window(xs=null,size=null,step=null){return ((result,sub)=>((step=__oak_js_default(step,1)),(result=[]),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>(__oak_cond)===true?((chunk)=>((chunk=slice(xs,i,__as_oak_string(i+size))),((__oak_cond)=>(__oak_cond)===true?((result=append(result,chunk))):null)(__oak_ideq(len(chunk),size)),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+step))))():null)((i<len(xs)))}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0),result))()},chunk=function chunk(xs=null,size=null){return ((result,sub)=>((result=[]),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>(__oak_cond)===true?((result=append(result,slice(xs,i,__as_oak_string(i+size)))),__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+size))):null)((i<len(xs)))}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0),result))()},count=function count(xs=null,pred=null){return ((pred=__oak_js_default(pred,identity)),reduce(xs,0,function _(acc=null,x=null,i=null){return __as_oak_string(acc+((pred(x,i))===true?1:0))}))},anyMatch=function anyMatch(xs=null,pred=null){return some(xs,pred)},allMatch=function allMatch(xs=null,pred=null){return every(xs,pred)},noneMatch=function noneMatch(xs=null,pred=null){return !(some(xs,pred))},_quickSort=function _quickSort(xs=null,comparator=null,low=null,high=null){return ((__oak_trampolined__quickSort)=>((__oak_trampolined__quickSort=function _(xs=null,comparator=null,low=null,high=null){return ((partition)=>(partition=function partition(low=null,high=null){return ((i,loop,pivot,temp)=>((pivot=__oak_acc(xs,__oak_obj_key((high)))),(i=(low-1)),loop=function loop(j=null){return ((__oak_trampolined_loop)=>((__oak_trampolined_loop=function _(j=null){return ((__oak_cond)=>(__oak_cond)===true?(((__oak_cond)=>(__oak_cond)===true?((temp)=>((i=__as_oak_string(i+1)),(temp=__oak_acc(xs,__oak_obj_key((i)))),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((i),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((i))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((i))]):(__oak_assgn_tgt[__oak_obj_key((i))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(xs),__oak_acc(xs,__oak_obj_key((j)))),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((j),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((j))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((j))]):(__oak_assgn_tgt[__oak_obj_key((j))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(xs),temp)))():null)(comparator(__oak_acc(xs,__oak_obj_key((j))),pivot)),__oak_trampoline(__oak_trampolined_loop,__as_oak_string(j+1))):null)((j<high))}),__oak_resolve_trampoline(__oak_trampolined_loop,j)))()},loop(low),(temp=__oak_acc(xs,__oak_obj_key((__as_oak_string(i+1))))),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((__as_oak_string(i+1)),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((__as_oak_string(i+1)))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((__as_oak_string(i+1)))]):(__oak_assgn_tgt[__oak_obj_key((__as_oak_string(i+1)))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(xs),__oak_acc(xs,__oak_obj_key((high)))),((__oak_assgn_tgt,__oak_assgn_val)=>(__is_oak_string(__oak_assgn_tgt)?__oak_assgn_tgt.assign((high),__oak_assgn_val):Array.isArray(__oak_assgn_tgt)?((__oak_assgn_tgt[__oak_obj_key((high))])=__oak_assgn_val):__oak_assgn_val===__Oak_Empty?delete (__oak_assgn_tgt[__oak_obj_key((high))]):(__oak_assgn_tgt[__oak_obj_key((high))])=__oak_assgn_val,__oak_assgn_tgt))(__as_oak_string(xs),temp),__as_oak_string(i+1)))()},((__oak_cond)=>(__oak_cond)===true?((p)=>((p=partition(low,high)),_quickSort(xs,comparator,low,(p-1)),__oak_trampoline(__oak_trampolined__quickSort,xs,comparator,__as_oak_string(p+1),high)))():null)((low<high))))()}),__oak_resolve_trampoline(__oak_trampolined__quickSort,xs,comparator,low,high)))()},naturalOrder=function naturalOrder(){return function _(a=null,b=null){return (a<b)}},reverseOrder=function reverseOrder(){return function _(a=null,b=null){return (b<a)}},comparing=function comparing(keyFn=null){return function _(a=null,b=null){return (keyFn(a)<keyFn(b))}},comparingDesc=function comparingDesc(keyFn=null){return function _(a=null,b=null){return (keyFn(b)<keyFn(a))}},thenComparing=function thenComparing(primary=null,secondary=null){return function _(a=null,b=null){return ((__oak_cond)=>__oak_eq(__oak_cond,primary(a,b))?true:__oak_eq(__oak_cond,primary(b,a))?false:secondary(a,b))(true)}},nullsFirst=function nullsFirst(comparator=null){return function _(a=null,b=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_ideq(a,null))?((__oak_ideq(b,null))===true?false:true):__oak_eq(__oak_cond,__oak_ideq(b,null))?false:comparator(a,b))(true)}},nullsLast=function nullsLast(comparator=null){return function _(a=null,b=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_ideq(a,null))?((__oak_ideq(b,null))===true?false:false):__oak_eq(__oak_cond,__oak_ideq(b,null))?true:comparator(a,b))(true)}},({__std_builtin_bits,__std_builtin_char,__std_builtin_codepoint,__std_builtin_cos,__std_builtin_float,__std_builtin_int,__std_builtin_keys,__std_builtin_len,__std_builtin_rand,__std_builtin_sin,__std_builtin_string,__std_builtin_time,__std_builtin_type,__std_builtin_wait,_asPredicate,_baseIterator,_excludeSeq,_filterObject,_filterSeq,_hToN,_nToH,_oakSlice,_quickSort,_separateSeq,allMatch,aloop,anyMatch,append,bits,char,chunk,clamp,clone,codepoint,compact,comparing,comparingDesc,constantly,contains__oak_qm,cos,count,debounce,__oak_js_default,distinct,drop,dropWhile,each,entries,error,every,exclude,filter,find,first,flatMap,flatten,float,fromEntries,fromHex,groupBy,identity,indexOf,int,is,join,keys,last,len,loop,map,merge,naturalOrder,noneMatch,nullsFirst,nullsLast,omit,once,parallel,partition,pick,println,rand,range,reduce,reverse,reverseOrder,rfind,rindexOf,separate,serial,sin,slice,some,sorted,stdin,string,take,takeLast,takeWhile,thenComparing,time,toHex,type,uniq,values,wait,window,zeros,zip})))()}),__oak_modularize(__Oak_String('str'),function _(){return ((_extend,_matchesAt__oak_qm,_oakIndexOf,_oakJoin,_oakReplace,_oakSplit,_replaceNonEmpty,_splitNonEmpty,_trimEndNonEmpty,_trimEndSpace,_trimStartNonEmpty,_trimStartSpace,checkRange,contains__oak_qm,cut,__oak_js_default,digit__oak_qm,endsWith__oak_qm,htmlDecode,htmlEncode,indexOf,join,letter__oak_qm,lower,lower__oak_qm,padEnd,padStart,reduce,replace,rindexOf,slice,space__oak_qm,split,startsWith__oak_qm,take,takeLast,trim,trimEnd,trimStart,upper,upper__oak_qm,word__oak_qm)=>(({__oak_js_default,slice,take,takeLast,reduce}=__oak_module_import(__Oak_String('std'))),checkRange=function checkRange(lo=null,hi=null){let checker;return checker=function checker(c=null){return ((p)=>((p=codepoint(c)),(__oak_left=>__oak_left===false?false:__oak_and(__oak_left,(p<=hi)))((lo<=p))))()}},upper__oak_qm=function upper__oak_qm(c=null){return (__oak_left=>__oak_left===false?false:__oak_and(__oak_left,(c<=__Oak_String('Z'))))((c>=__Oak_String('A')))},lower__oak_qm=function lower__oak_qm(c=null){return (__oak_left=>__oak_left===false?false:__oak_and(__oak_left,(c<=__Oak_String('z'))))((c>=__Oak_String('a')))},digit__oak_qm=function digit__oak_qm(c=null){return (__oak_left=>__oak_left===false?false:__oak_and(__oak_left,(c<=__Oak_String('9'))))((c>=__Oak_String('0')))},space__oak_qm=function space__oak_qm(c=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__Oak_String(' '))?true:__oak_eq(__oak_cond,__Oak_String('\t'))?true:__oak_eq(__oak_cond,__Oak_String('\n'))?true:__oak_eq(__oak_cond,__Oak_String('\r'))?true:__oak_eq(__oak_cond,__Oak_String('\f'))?true:false)(c)},letter__oak_qm=function letter__oak_qm(c=null){return (__oak_left=>__oak_left===true?true:__oak_or(__oak_left,lower__oak_qm(c)))(upper__oak_qm(c))},word__oak_qm=function word__oak_qm(c=null){return (__oak_left=>__oak_left===true?true:__oak_or(__oak_left,digit__oak_qm(c)))(letter__oak_qm(c))},join=function join(strings=null,joiner=null){return (__oak_eq(__oak_js_default(___s_join,null),null)?_oakJoin(strings,joiner):___s_join(strings,joiner))},_oakJoin=function _oakJoin(strings=null,joiner=null){return ((joiner=__oak_js_default(joiner,__Oak_String(''))),(__oak_eq(len(strings),0)?__Oak_String(''):reduce(slice(strings,1),__oak_acc(strings,0),function _(a=null,b=null){return __as_oak_string(__as_oak_string(a+joiner)+b)})))},startsWith__oak_qm=function startsWith__oak_qm(s=null,prefix=null){return __oak_ideq(take(s,len(prefix)),prefix)},endsWith__oak_qm=function endsWith__oak_qm(s=null,suffix=null){return __oak_ideq(takeLast(s,len(suffix)),suffix)},_matchesAt__oak_qm=function _matchesAt__oak_qm(s=null,substr=null,idx=null){return ((__oak_cond)=>__oak_eq(__oak_cond,0)?true:__oak_eq(__oak_cond,1)?__oak_ideq(__oak_acc(s,__oak_obj_key((idx))),substr):((max,sub)=>((max=len(substr)),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq(i,max))?true:__oak_eq(__oak_cond,__oak_eq((__oak_acc(s,__oak_obj_key((__as_oak_string(idx+i))))),__oak_acc(substr,__oak_obj_key((i)))))?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)):false)(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))())(len(substr))},indexOf=function indexOf(s=null,substr=null){return (__oak_eq(__oak_js_default(___s_indexof,null),null)?_oakIndexOf(s,substr):___s_indexof(s,substr))},_oakIndexOf=function _oakIndexOf(s=null,substr=null){return ((max,sub)=>((max=(len(s)-len(substr))),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,_matchesAt__oak_qm(s,substr,i))?i:__oak_eq(__oak_cond,(i<max))?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+1)):-1)(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(0)))()},rindexOf=function rindexOf(s=null,substr=null){return ((max,sub)=>((max=(len(s)-len(substr))),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,_matchesAt__oak_qm(s,substr,i))?i:__oak_eq(__oak_cond,(i>0))?__oak_trampoline(__oak_trampolined_sub,(i-1)):-1)(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},sub(max)))()},contains__oak_qm=function contains__oak_qm(s=null,substr=null){return (__oak_eq(__oak_js_default(___s_contains,null),null)?(_oakIndexOf(s,substr)>=0):___s_contains(s,substr))},cut=function cut(s=null,sep=null){let idx;return (__oak_eq((idx=indexOf(s,sep)),-1)?[s,__Oak_String('')]:[slice(s,0,idx),slice(s,__as_oak_string(idx+len(sep)))])},lower=function lower(s=null){return reduce(s,__Oak_String(''),function _(acc=null,c=null){return ((upper__oak_qm(c))===true?__oak_push(acc,char(__as_oak_string(codepoint(c)+32))):__oak_push(acc,c))})},upper=function upper(s=null){return reduce(s,__Oak_String(''),function _(acc=null,c=null){return ((lower__oak_qm(c))===true?__oak_push(acc,char((codepoint(c)-32))):__oak_push(acc,c))})},_replaceNonEmpty=function _replaceNonEmpty(s=null,old=null,__oak_js_new=null){return ((lnew,lold,sub)=>((lold=len(old)),(lnew=len(__oak_js_new)),sub=function sub(acc=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null){return ((__oak_cond)=>__oak_eq(__oak_cond,_matchesAt__oak_qm(acc,old,i))?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(__as_oak_string(slice(acc,0,i)+__oak_js_new)+slice(acc,__as_oak_string(i+lold))),__as_oak_string(i+lnew)):__oak_eq(__oak_cond,(i<len(acc)))?__oak_trampoline(__oak_trampolined_sub,acc,__as_oak_string(i+1)):acc)(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i)))()},sub(s,0)))()},replace=function replace(s=null,old=null,__oak_js_new=null){return (__oak_eq(__oak_js_default(___s_replace,null),null)?_oakReplace(s,old,__oak_js_new):___s_replace(s,old,__oak_js_new))},_oakReplace=function _oakReplace(s=null,old=null,__oak_js_new=null){return (__oak_eq(old,__Oak_String(''))?s:_replaceNonEmpty(s,old,__oak_js_new))},_splitNonEmpty=function _splitNonEmpty(s=null,sep=null){return ((coll,lsep,sub)=>((coll=[]),(lsep=len(sep)),sub=function sub(acc=null,i=null,last=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(acc=null,i=null,last=null){return ((__oak_cond)=>__oak_eq(__oak_cond,_matchesAt__oak_qm(acc,sep,i))?(__oak_push(coll,slice(acc,last,i)),__oak_trampoline(__oak_trampolined_sub,acc,__as_oak_string(i+lsep),__as_oak_string(i+lsep))):__oak_eq(__oak_cond,(i<len(acc)))?__oak_trampoline(__oak_trampolined_sub,acc,__as_oak_string(i+1),last):__oak_push(coll,slice(acc,last)))(true)}),__oak_resolve_trampoline(__oak_trampolined_sub,acc,i,last)))()},sub(s,0,0)))()},split=function split(s=null,sep=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__oak_eq((__oak_js_default(___s_split,null)),null))?_oakSplit(s,sep):__oak_eq(__oak_cond,__oak_ideq(type(sep),Symbol.for('string')))?___s_split(s,sep):_oakSplit(s,sep))(true)},_oakSplit=function _oakSplit(s=null,sep=null){return ((__oak_cond)=>__oak_eq(__oak_cond,null)?reduce(s,[],function _(acc=null,c=null){return __oak_push(acc,c)}):__oak_eq(__oak_cond,__Oak_String(''))?reduce(s,[],function _(acc=null,c=null){return __oak_push(acc,c)}):_splitNonEmpty(s,sep))(sep)},_extend=function _extend(pad=null,n=null){return ((part,sub,times)=>((times=int((n/len(pad)))),(part=(n%len(pad))),sub=function sub(base=null,i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(base=null,i=null){return (__oak_eq(i,0)?__oak_push(base,slice(pad,0,part)):__oak_trampoline(__oak_trampolined_sub,__oak_push(base,pad),(i-1)))}),__oak_resolve_trampoline(__oak_trampolined_sub,base,i)))()},sub(__Oak_String(''),times)))()},padStart=function padStart(s=null,n=null,pad=null){return (((len(s)>=n))===true?s:__oak_push(_extend(pad,(n-len(s))),s))},padEnd=function padEnd(s=null,n=null,pad=null){return (((len(s)>=n))===true?s:__as_oak_string(s+_extend(pad,(n-len(s)))))},_trimStartSpace=function _trimStartSpace(s=null){return ((firstNonSpace,subStart)=>(subStart=function subStart(i=null){return ((__oak_trampolined_subStart)=>((__oak_trampolined_subStart=function _(i=null){return ((space__oak_qm(__oak_acc(s,__oak_obj_key((i)))))===true?__oak_trampoline(__oak_trampolined_subStart,__as_oak_string(i+1)):i)}),__oak_resolve_trampoline(__oak_trampolined_subStart,i)))()},(firstNonSpace=subStart(0)),slice(s,firstNonSpace)))()},_trimStartNonEmpty=function _trimStartNonEmpty(s=null,prefix=null){return ((idx,lpref,max,sub)=>((max=len(s)),(lpref=len(prefix)),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return (((i<max))===true?((_matchesAt__oak_qm(s,prefix,i))===true?__oak_trampoline(__oak_trampolined_sub,__as_oak_string(i+lpref)):i):i)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},(idx=sub(0)),slice(s,idx)))()},trimStart=function trimStart(s=null,prefix=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__Oak_String(''))?s:__oak_eq(__oak_cond,null)?_trimStartSpace(s):_trimStartNonEmpty(s,prefix))(prefix)},_trimEndSpace=function _trimEndSpace(s=null){return ((lastNonSpace,subEnd)=>(subEnd=function subEnd(i=null){return ((__oak_trampolined_subEnd)=>((__oak_trampolined_subEnd=function _(i=null){return ((space__oak_qm(__oak_acc(s,__oak_obj_key((i)))))===true?__oak_trampoline(__oak_trampolined_subEnd,(i-1)):i)}),__oak_resolve_trampoline(__oak_trampolined_subEnd,i)))()},(lastNonSpace=subEnd((len(s)-1))),slice(s,0,__as_oak_string(lastNonSpace+1))))()},_trimEndNonEmpty=function _trimEndNonEmpty(s=null,suffix=null){return ((idx,lsuf,sub)=>((lsuf=len(suffix)),sub=function sub(i=null){return ((__oak_trampolined_sub)=>((__oak_trampolined_sub=function _(i=null){return (((i>-1))===true?((_matchesAt__oak_qm(s,suffix,(i-lsuf)))===true?__oak_trampoline(__oak_trampolined_sub,(i-lsuf)):i):i)}),__oak_resolve_trampoline(__oak_trampolined_sub,i)))()},(idx=sub(len(s))),slice(s,0,idx)))()},trimEnd=function trimEnd(s=null,suffix=null){return ((__oak_cond)=>__oak_eq(__oak_cond,__Oak_String(''))?s:__oak_eq(__oak_cond,null)?_trimEndSpace(s):_trimEndNonEmpty(s,suffix))(suffix)},trim=function trim(s=null,part=null){return trimEnd(trimStart(s,part),part)},htmlEncode=function htmlEncode(s=null){return (replace(replace(replace(replace(replace(s,__Oak_String('&'),__Oak_String('&amp;')),__Oak_String('<'),__Oak_String('&lt;')),__Oak_String('>'),__Oak_String('&gt;')),__Oak_String('"'),__Oak_String('&quot;')),char(39),__Oak_String('&apos;')))},htmlDecode=function htmlDecode(s=null){return (replace(replace(replace(replace(s,__Oak_String('&quot;'),__Oak_String('"')),__Oak_String('&apos;'),char(39)),__Oak_String('&lt;'),__Oak_String('<')),__Oak_String('&amp;'),__Oak_String('&')))},({_extend,_matchesAt__oak_qm,_oakIndexOf,_oakJoin,_oakReplace,_oakSplit,_replaceNonEmpty,_splitNonEmpty,_trimEndNonEmpty,_trimEndSpace,_trimStartNonEmpty,_trimStartSpace,checkRange,contains__oak_qm,cut,__oak_js_default,digit__oak_qm,endsWith__oak_qm,htmlDecode,htmlEncode,indexOf,join,letter__oak_qm,lower,lower__oak_qm,padEnd,padStart,reduce,replace,rindexOf,slice,space__oak_qm,split,startsWith__oak_qm,take,takeLast,trim,trimEnd,trimStart,upper,upper__oak_qm,word__oak_qm})))()}),(__Oak_Import_Aliases=({})),__oak_module_import(__Oak_String('/home/user/magnolia/www/src/highlight.js.oak')))
}
