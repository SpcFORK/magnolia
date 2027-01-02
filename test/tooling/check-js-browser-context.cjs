// Exercise generated browser-target JavaScript without Node's process/require.
// This is a VM-hosted approximation, not a browser, canvas or GPU test.
// It executes the supplied bundle; node:vm is NOT a security sandbox. Run it
// only on trusted bundles in an isolated environment, never on untrusted code.
const fs = require('node:fs');
const vm = require('node:vm');
const { TextEncoder, TextDecoder } = require('node:util');

const [file, expected] = process.argv.slice(2);
if (!file || expected === undefined) {
  console.error('usage: node test/tooling/check-js-browser-context.cjs bundle.js expected-output');
  process.exit(2);
}
const output = [];
const context = vm.createContext({
  console: { log: (...args) => output.push(args.map(String).join(' ')), error: (...args) => { throw new Error(args.join(' ')); } },
  TextEncoder, TextDecoder, setTimeout, clearTimeout, setInterval, clearInterval,
});
try {
  vm.runInContext(fs.readFileSync(file, 'utf8'), context, { filename: file, timeout: 30000 });
  // Match shell command substitution used by CI, which removes trailing newlines.
  const actual = output.join('\n').replace(/\n+$/, '');
  if (actual !== expected) throw new Error(`expected ${JSON.stringify(expected)}, got ${JSON.stringify(actual)}`);
  console.log(`PASS browser-like JS context: ${file}`);
} catch (err) {
  console.error(err.stack || err);
  process.exitCode = 1;
}
