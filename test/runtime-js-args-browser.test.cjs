'use strict';
// Actual browser page and dedicated worker using the trusted generated fixture.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const {chromium} = require('playwright-core');
const projectFile = require('../tools/trusted-project-file.cjs');
const path = projectFile('tmp/runtime-js-args.js', '.js', 'runtime args test bundle');
const source = fs.readFileSync(path, 'utf8');
(async () => {
 const browser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH || undefined,
  headless: true, args: ['--no-sandbox', '--disable-dev-shm-usage']});
 try {
  const page = await browser.newPage();
  // A browser-facing bundler may expose a process shim without Node APIs.
  await page.addInitScript(() => { globalThis.process = {browser: true, versions: {}}; });
  await page.goto('about:blank');
  await page.addScriptTag({path});
  const pageResult = await page.evaluate(() => ({
   url: location.href, count: oakArgsCount, procCount: oakProcArgsCount,
   arg: Array.from(oakArgsFirst), proc: Array.from(oakProcArgsFirst)
  }));
  assert.equal(pageResult.count, 1);
  assert.equal(pageResult.procCount, 1);
  assert.deepEqual(pageResult.arg, Array.from(Buffer.from(pageResult.url, 'utf8')));
  assert.deepEqual(pageResult.proc, pageResult.arg);
  const result = await page.evaluate(src => new Promise((resolve, reject) => {
   const script = src + '\npostMessage({url: location.href, count: oakArgsCount, procCount: oakProcArgsCount, arg: Array.from(oakArgsFirst), proc: Array.from(oakProcArgsFirst)});';
   const url = URL.createObjectURL(new Blob([script], {type: 'text/javascript'}));
   const worker = new Worker(url);
   const finish = () => { worker.terminate(); URL.revokeObjectURL(url); };
   worker.onmessage = e => { finish(); resolve(e.data); };
   worker.onerror = e => { finish(); reject(new Error(e.message)); };
  }), source);
  assert.match(result.url, /^blob:/);
  assert.equal(result.count, 1);
  assert.equal(result.procCount, 1);
  assert.deepEqual(result.arg, Array.from(Buffer.from(result.url, 'utf8')));
  assert.deepEqual(result.proc, result.arg);
  console.log('JS runtime args passed in Chromium page and dedicated worker');
 } finally { await browser.close(); }
})().catch(e => { console.error(e); process.exitCode = 1; });
