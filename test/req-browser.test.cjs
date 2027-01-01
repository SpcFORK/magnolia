const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');
const assert = require('node:assert/strict');
const bundle = process.argv[2];
if (!bundle) throw new Error('usage: node test/req-browser.test.cjs bundle.js');
const root = path.resolve(process.cwd());
const resolvedBundle = path.resolve(root, bundle);
const rel = path.relative(root, resolvedBundle);
if (rel.startsWith('..') || path.isAbsolute(rel)) {
 throw new Error('bundle path must be within project root');
}
if (path.extname(resolvedBundle) !== '.js') {
 throw new Error('bundle must be a .js file');
}
const code = fs.readFileSync(resolvedBundle, 'utf8');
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
