'use strict';
// Execute only the repository's trusted build artifact. Node's vm module is
// not a security boundary and these tests are not a substitute for a browser.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const projectFile = require('../tools/trusted-project-file.cjs');
const path = projectFile('tmp/runtime-js-args.js', '.js', 'runtime args test bundle');
const source = fs.readFileSync(path, 'utf8');
const bytes = s => Array.from(Buffer.from(s, 'utf8'));
function run(globals) {
 const ctx = vm.createContext({...globals});
 vm.runInContext(source, ctx, {filename: path, timeout: 30000});
 return {
  argsCount: ctx.oakArgsCount,
  procCount: ctx.oakProcArgsCount,
  args: ctx.oakArgsFirst == null ? null : Array.from(ctx.oakArgsFirst),
  proc: ctx.oakProcArgsFirst == null ? null : Array.from(ctx.oakProcArgsFirst)
 };
}
function one(value) { return {argsCount: 1, procCount: 1, args: bytes(value), proc: bytes(value)}; }
const url = 'https://example.test/😀?name=é';
assert.deepEqual(run({location: {href: url}}), one(url), 'worker-like context has location but no window');
assert.deepEqual(run({window: {location: {href: url}}, location: {href: url}}), one(url), 'page uses global location');
assert.deepEqual(run({}), {argsCount: 0, procCount: 0, args: null, proc: null}, 'no location gives no invented argument');
assert.deepEqual(run({location: {href: 123}}), {argsCount: 0, procCount: 0, args: null, proc: null}, 'invalid location is not an argument');
const nodeArg = '/tmp/é-😀';
assert.deepEqual(run({process: {argv: [nodeArg], pid: 1, cwd: () => '/tmp', versions: {node: '22.0.0'}, release: {name: 'node'}}}), one(nodeArg), 'Node arguments preserve UTF-8 in args and runtime.proc');
assert.deepEqual(run({process: {browser: true, versions: {}}, location: {href: url}}), one(url), 'browser process shims are not mistaken for Node');
const realNode = run({process});
assert.equal(realNode.argsCount, process.argv.length);
assert.equal(realNode.procCount, process.argv.length);
assert.deepEqual(realNode.args, bytes(process.argv[0]));
assert.deepEqual(realNode.proc, realNode.args);
console.log('JS runtime args host-context checks passed');
