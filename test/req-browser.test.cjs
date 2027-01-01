const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const projectFile = require('../tools/trusted-project-file.cjs');
const assert = require('node:assert/strict');
// Execute only the known build artifact, never an arbitrary caller-selected file.
if (process.argv.length > 2 && process.argv[2] !== 'tmp/req-browser.js') {
  throw new Error('expected trusted build artifact tmp/req-browser.js');
}
const resolvedBundle = projectFile('tmp/req-browser.js', '.js', 'bundle');
const absoluteBundle = path.resolve(resolvedBundle);
if (path.extname(absoluteBundle) !== '.js') throw new Error('bundle must be a .js file');
const stat = fs.statSync(absoluteBundle);
if (!stat.isFile()) throw new Error('bundle must be a regular file');
if (stat.size > 10 * 1024 * 1024) throw new Error('bundle too large');
const code = fs.readFileSync(absoluteBundle, 'utf8');
function context(fetch) {
 const g = {URL, console, setTimeout, clearTimeout};
 if (fetch !== undefined) g.fetch = fetch;
 vm.runInNewContext(code, g, {timeout:30000});
 return g;
}
function call(c, data) {return new Promise(resolve => c.MagnoliaTestReq(data, resolve));}
function text(value) {return value && typeof value.valueOf === 'function' ? value.valueOf() : value;}
(async () => {
 const url = 'https://example.invalid/p?token=secret';
 const thrown = context(() => { throw new TypeError('network leaked secret password'); });
 const e = await call(thrown, {method:'GET',url});
 assert.equal(Symbol.keyFor(e.phase),'send'); assert.equal(Symbol.keyFor(e.kind),'network');
 assert.equal(text(e.url),'https://example.invalid/p?[redacted]');
 assert.match(text(e.hint), /CORS/); assert.doesNotMatch(text(e.error), /secret|password/);
 const credentials = await call(thrown,{url:'https://user:password@example.invalid/p?token=secret'});
 assert.equal(Symbol.keyFor(credentials.phase),'validate'); assert.match(text(credentials.hint),/Authorization/); assert.doesNotMatch(text(credentials.error),/password|secret/);
 const invalid = await call(thrown,{url:'ftp://user:password@example.invalid/?token=secret'});
 assert.equal(Symbol.keyFor(invalid.phase),'validate'); assert.doesNotMatch(text(invalid.error), /password|secret/);
 const badMethod = await call(thrown,{method:'BAD secret',url:'https://example.invalid/'});
 assert.equal(Symbol.keyFor(badMethod.phase),'validate'); assert.equal(text(badMethod.method),'<invalid method>'); assert.doesNotMatch(text(badMethod.error),/secret/);
 const missing = await call(context(undefined), {url:'https://example.invalid/'});
 assert.equal(Symbol.keyFor(missing.phase),'availability'); assert.match(text(missing.hint), /transport/);
 const broken = context(async () => ({type:'basic',status:200,headers:{forEach(){}},arrayBuffer:async () => {throw new Error('private');}}));
 const read = await call(broken, {url:'https://example.invalid/'});
 assert.equal(Symbol.keyFor(read.phase),'read'); assert.doesNotMatch(text(read.error), /private/);
 const redirect = context(async () => ({type:'opaqueredirect'}));
 const r = await call(redirect, {url:'https://example.invalid/'});
 assert.equal(Symbol.keyFor(r.phase),'redirect');
 console.log('req-browser-diagnostics-ok');
})().catch(err => { console.error(err); process.exitCode=1; });
