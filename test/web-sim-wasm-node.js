// Independent Node WebAssembly oracle for the same binary used by the
// Magnolia web-sim native-host integration. This is not a browser test.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const bytes = fs.readFileSync('test/fixtures/web-sim-import.wasm');
assert.throws(() => new WebAssembly.Module(Buffer.from('not wasm')), WebAssembly.CompileError);
const mod = new WebAssembly.Module(bytes);
assert.throws(() => new WebAssembly.Instance(mod, { host: {} }), WebAssembly.LinkError);
const inst = new WebAssembly.Instance(mod, { host: { add: (a, b) => a + b } });
const first = inst.exports.main(2);
const second = inst.exports.main(7);
assert.equal(first, 42);
assert.equal(second, 47);
const memory = new Uint8Array(inst.exports.memory.buffer);
memory.set(Buffer.from('hello'), 16);
const contents = Buffer.from(memory.subarray(16, 21)).toString();
assert.equal(contents, 'hello');
assert.throws(() => new DataView(inst.exports.memory.buffer).getUint8(1000000000), RangeError);
console.log(`web-sim-wasm-result=${first},${second},${contents}`);
