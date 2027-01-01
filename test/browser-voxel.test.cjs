// Generated optional Voxel-enabled browser host, running in a browser-like VM.
// node:vm is not a security boundary. Only load a trusted generated bundle.
const fs = require('node:fs');
const path = require('node:path');
const path = require('node:path');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const bundleArg = process.argv[2];
if (!bundleArg) throw new Error('usage: node --experimental-vm-modules test/browser-voxel.test.cjs bundle.mjs');
const safeRoot = path.resolve(__dirname, '..');
const bundle = path.resolve(safeRoot, bundleArg);
if (!bundle.startsWith(safeRoot + path.sep)) {
 throw new Error('bundle path must be within repository root');
}
if (path.extname(bundle) !== '.mjs') {
 throw new Error('bundle must be a .mjs file');
}
if (!bundle) throw new Error('usage: node --experimental-vm-modules test/browser-voxel.test.cjs bundle.mjs');
const allowedRoot = path.resolve(__dirname);
const bundlePath = path.resolve(process.cwd(), bundle);
if (!bundlePath.startsWith(allowedRoot + path.sep)) {
 throw new Error(`bundle must be within ${allowedRoot}`);
}
if (path.extname(bundlePath) !== '.mjs') {
 throw new Error('bundle must be a .mjs file');
}
const st = fs.statSync(bundlePath, {throwIfNoEntry: true});
if (!st.isFile()) {
 throw new Error('bundle must be a regular file');
}
(async () => {
 const context = vm.createContext({TextEncoder, TextDecoder, URL, console, setTimeout, clearTimeout, setInterval, clearInterval});
 const module = new vm.SourceTextModule(fs.readFileSync(bundlePath, 'utf8'), {context, identifier: bundlePath});
 await module.link(() => {throw new Error('unexpected module import')});
 await module.evaluate({timeout: 30000});
 const b = module.namespace.default.api.createSimulation();
 b.route('/voxel', `<p id="msg">old</p><script type="text/x-voxel">var who = "世界"; document.querySelector("#msg").textContent = "Hello " + who;</script>`);
 let nav = b.navigate('/voxel'); b.pump(); assert.equal((await nav).type, 'ok');
 assert.equal(b.snapshot().lines[0], 'Hello 世界');
 assert.equal(b.snapshot().scripts.applied, 1);
 const painted = [];
 const canvas = {width: 200, height: 100, getContext: () => ({fillRect(){}, fillText(text) {painted.push(text)}})};
 assert.equal(b.render(canvas).type, 'ok'); assert.ok(painted.includes('Hello 世界'));
 b.route('/unsupported', '<p id="msg">safe</p><script type="text/x-voxel">document.querySelector("#msg").textContent = "wrong"; syscall io_out("not run");</script>');
 nav = b.navigate('/unsupported'); b.pump(); await nav;
 assert.equal(b.snapshot().lines[0], 'safe'); assert.equal(b.snapshot().scripts.skipped, 1);
 b.close(); console.log('browser-voxel-ok');
})().catch(e => {console.error(e); process.exitCode=1});
