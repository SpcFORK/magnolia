// Generated optional Voxel-enabled browser host, running in a browser-like VM.
// node:vm is not a security boundary. Only load a trusted generated bundle.
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const { TextEncoder, TextDecoder } = require('node:util');
const projectFile = require('../tools/trusted-project-file.cjs');
// Execute only the known build artifact, never an arbitrary caller-selected file.
if (process.argv.length > 2 && process.argv[2] !== 'tmp/browser-voxel-web-lib.mjs') {
  throw new Error('expected trusted build artifact tmp/browser-voxel-web-lib.mjs');
}
const bundlePath = projectFile('tmp/browser-voxel-web-lib.mjs', '.mjs', 'bundle');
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
 const canvas = {width: 200, height: 100, getContext: () => ({save(){}, restore(){}, fillRect(){}, fillText(text) {painted.push(text)}})};
 assert.equal(b.render(canvas).type, 'ok'); assert.ok(painted.includes('Hello 世界'));
 b.route('/unsupported', '<p id="msg">safe</p><script type="text/x-voxel">document.querySelector("#msg").textContent = "wrong"; syscall io_out("not run");</script>');
 nav = b.navigate('/unsupported'); b.pump(); await nav;
 assert.equal(b.snapshot().lines[0], 'safe'); assert.equal(b.snapshot().scripts.skipped, 1);
 b.close(); console.log('browser-voxel-ok');
})().catch(e => {console.error(e); process.exitCode=1});
