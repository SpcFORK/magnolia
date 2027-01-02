'use strict';
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const root = path.resolve(__dirname, '../../tools/oak-vscode');
const extensionRequire = require('node:module').createRequire(path.join(root, 'package.json'));
const textmate = extensionRequire('vscode-textmate');
const oniguruma = extensionRequire('vscode-oniguruma');

async function main() {
  const pkg = JSON.parse(fs.readFileSync(path.join(root, 'package.json'), 'utf8'));
  const config = JSON.parse(fs.readFileSync(path.join(root, 'language-configuration.json'), 'utf8'));
  assert.deepEqual(pkg.contributes.languages[0].extensions, ['.oak', '.ok', '.mag', '.mg']);
  assert.equal(config.comments.lineComment, '//');
  assert.equal(config.comments.blockComment, undefined);
  assert(!config.autoClosingPairs.some(pair => pair.open === '"'));
  const wasm = fs.readFileSync(extensionRequire.resolve('vscode-oniguruma/release/onig.wasm'));
  await oniguruma.loadWASM(wasm.buffer.slice(wasm.byteOffset, wasm.byteOffset + wasm.byteLength));
  const registry = new textmate.Registry({
    onigLib: Promise.resolve({createOnigScanner: patterns => new oniguruma.OnigScanner(patterns), createOnigString: s => new oniguruma.OnigString(s)}),
    loadGrammar: async scope => scope === 'source.oak' ? textmate.parseRawGrammar(fs.readFileSync(path.join(root, 'syntaxes/oak.tmLanguage.json'), 'utf8'), 'oak.tmLanguage.json') : null,
  });
  const grammar = await registry.loadGrammar('source.oak');
  function assertScope(line, needle, scope, state = textmate.INITIAL) {
    const at = line.indexOf(needle);
    assert(at >= 0, `${needle} missing from test line`);
    const tokens = grammar.tokenizeLine(line, state).tokens;
    const token = tokens.find(t => t.startIndex <= at && at < t.endIndex);
    assert(token, `no token for ${needle}`);
    assert(token.scopes.some(s => s === scope), `${line} ${needle}: expected ${scope}; got ${token.scopes}`);
  }
  const cases = [
    ['mc twice(x) x + x', 'mc', 'keyword.control.oak'],
    ['cs Counter(start) start', 'cs', 'keyword.control.oak'],
    ['cs Counter(start) start', 'Counter', 'entity.name.type.class.oak'],
    ['cs λ?(x) x', 'λ?', 'entity.name.type.class.oak'],
    ['obj.member', 'member', 'variable.other.property.oak'],
    ['obj.method()', 'method', 'entity.name.function.oak'],
    ["'a\\\\n'", '\\\\n', 'constant.character.escape.oak'],
    ['x := {a: 1, b: 2}', ',', 'punctuation.separator.oak'],
    ['fn valid?(x) true', 'valid?', 'entity.name.function.oak'],
    ['fn λ?(x) x', 'λ?', 'entity.name.function.oak'],
    ['name := :ready', ':ready', 'constant.other.symbol.oak'],
    ['name := :123', ':123', 'constant.other.symbol.oak'],
    ['name := ?', '?', 'constant.language.null.oak'],
    ['x := 0xFF + 0b101 + 1e-9', '0xFF', 'constant.numeric.oak'],
    ['x := 0xFF + 0b101 + 1e-9', '0b101', 'constant.numeric.oak'],
    ['x := 0xFF + 0b101 + 1e-9', '1e-9', 'constant.numeric.oak'],
    ['rows.0.a |> f()', '|>', 'keyword.operator.oak'],
    ['x := 2 ** 3', '**', 'keyword.operator.oak'],
    ['xs... ', '...', 'keyword.operator.oak'],
    ["x := 'not // a comment'", '//', 'string.quoted.single.oak'],
    ['// mc and 123', 'mc', 'comment.line.double-slash.oak'],
    ['λ? := 1', 'λ?', 'variable.other.oak'],
    ['mc? := 1', 'mc', 'variable.other.oak'],
    ['foo! := 1', '!', 'variable.other.oak'],
    ['!foo', '!', 'keyword.operator.oak'],
    ['obj := {key:value}', 'value', 'variable.other.oak'],
  ];
  for (const [line, needle, scope] of cases) assertScope(line, needle, scope);
  for (const [line, needle, forbidden] of [
    ['mc? := 1', 'mc', 'keyword.control.oak'],
    ['obj := {key:value}', 'value', 'constant.other.symbol.oak'],
    ['/* not a block comment */', 'not', 'comment.block.oak'],
    ['foo? := 1', '?', 'constant.language.null.oak'],
  ]) {
    const at = line.indexOf(needle);
    const token = grammar.tokenizeLine(line).tokens.find(t => t.startIndex <= at && at < t.endIndex);
    assert(!token.scopes.includes(forbidden), `${line}: unexpected ${forbidden}`);
  }
  const first = grammar.tokenizeLine("x := 'first", textmate.INITIAL);
  assertScope('second\' // done', 'second', 'string.quoted.single.oak', first.ruleStack);
  console.log(`TextMate grammar: ${cases.length + 1} checks passed`);
}
main().catch(err => { console.error(err); process.exitCode = 1; });
