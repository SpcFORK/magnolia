// Measure checked redraws through the generated browser API; trusted bundles only.
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { pathToFileURL } from 'node:url';
import { performance } from 'node:perf_hooks';
import { resolve, relative, isAbsolute } from 'node:path';

const [bundle, fixture, countArg = '50'] = process.argv.slice(2);
const count = Number(countArg);
if (!bundle || !fixture || !Number.isSafeInteger(count) || count < 1 || count > 10000) throw Error('usage: node bench-browser-redraw.mjs BUNDLE HTML [ITERATIONS]');

const ROOT = resolve(process.cwd());
const ensureWithinRoot = (inputPath, label) => {
  const absolutePath = resolve(ROOT, inputPath);
  const rel = relative(ROOT, absolutePath);
  if (rel.startsWith('..') || isAbsolute(rel)) throw Error(`${label} must be within ${ROOT}`);
  return absolutePath;
};

const bundlePath = ensureWithinRoot(bundle, 'BUNDLE');
const fixturePath = ensureWithinRoot(fixture, 'HTML');
const api = (await import(pathToFileURL(bundlePath))).default.api;
const html = readFileSync(fixturePath, 'utf8');
const digest = value => createHash('sha256').update(JSON.stringify(value)).digest('hex');
const b = api.createSimulation();
if (b.route('/study', html).type !== 'ok') throw Error('route failed');
const start = performance.now();
const nav = b.navigate('/study');
b.pump();
const loaded = await nav;
const navMs = performance.now() - start;
if (loaded.type !== 'ok') throw Error(`navigation failed: ${JSON.stringify(loaded)}`);
const snapshot = b.snapshot();
const results = {};
for (const [name, width, height] of [['tall', 800, 600], ['scroll', 400, 140]]) {
  const first = b.drawList(width, height);
  if (first.type !== 'ok') throw Error(`draw failed: ${JSON.stringify(first)}`);
  if (name === 'scroll' && first.scroll.max <= 0) throw Error('scroll workload must overflow');
  const expected = digest(first);
  for (let i = 0; i < 5; i++) if (digest(b.drawList(width, height)) !== expected) throw Error('warmup output changed');
  // Timing includes JS/Oak conversion and draw-list construction, but not canvas
  // painting. Hashing every result prevents timing an unchecked wrong result.
  const t = performance.now();
  for (let i = 0; i < count; i++) if (digest(b.drawList(width, height)) !== expected) throw Error('draw output changed');
  results[name] = {ms_per_draw: (performance.now() - t) / count, hash: expected,
                   ops: first.value.length, links: first.links.length, scroll: first.scroll};
}
const data = {node: process.version, count, html_bytes: Buffer.byteLength(html), html_sha256: createHash('sha256').update(html).digest('hex'),
  nav_ms: navMs, title: snapshot.title, lines: snapshot.lines, links: snapshot.links.length, scripts: snapshot.scripts, results};
b.close();
console.log(JSON.stringify(data));
