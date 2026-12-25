import puppeteer from 'puppeteer-core';
import http from 'node:http';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
const dir = path.dirname(fileURLToPath(import.meta.url));
const bundle = path.resolve(process.env.MG_BUNDLE || path.join(dir, '../../build/web-sound-control.js'));
const files = {
  '/': [await readFile(path.join(dir, 'index.html')), 'text/html; charset=utf-8'],
  '/sound.js': [await readFile(bundle), 'text/javascript; charset=utf-8'],
  '/gui-sound-browser.js': [await readFile(path.join(dir, '../../lib/gui-sound-browser.js')), 'text/javascript; charset=utf-8'],
};
const server = http.createServer((req, res) => {
  const file = files[req.url];
  if (!file) { res.writeHead(404); res.end(); return; }
  res.writeHead(200, { 'content-type': file[1] }); res.end(file[0]);
});
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
let browser;
try {
  let executablePath = process.env.CHROME, args = [];
  if (!executablePath) {
    const chromium = (await import('@sparticuz/chromium')).default;
    executablePath = await chromium.executablePath();
    args = chromium.args.filter(a => a !== '--disable-web-security');
  }
  browser = await puppeteer.launch({ executablePath, args: [...args, '--mute-audio'], headless: true });
  const page = await browser.newPage();
  const errors = [];
  let failPage;
  const pageFailed = new Promise((_, reject) => { failPage = reject; });
  page.on('pageerror', error => { errors.push(error.message); failPage(error); });
  await Promise.race([page.goto(`http://127.0.0.1:${server.address().port}/`, { waitUntil: 'load' }), pageFailed]);
  const waitStatus = async status => {
    await Promise.race([page.waitForFunction(s => globalThis.soundSnapshot?.status === s || globalThis.soundFailureMessage,
      { timeout: 8000 }, status), pageFailed]);
    const failure = await page.evaluate(() => globalThis.soundFailureMessage);
    if (failure) throw new Error(`sound operation failed: ${failure}`);
  };
  await waitStatus('ready');
  await page.click('#play');
  await waitStatus('playing');
  await page.$eval('#volume', e => { e.value = '0.25'; e.dispatchEvent(new Event('input')); });
  await page.click('#mute');
  await page.$eval('#seek', e => { e.value = '1'; e.dispatchEvent(new Event('change')); });
  await page.waitForFunction(() => globalThis.soundSnapshot?.position >= 0.9 || globalThis.soundFailureMessage, { timeout: 8000 });
  await page.click('#pause');
  await waitStatus('paused');
  const paused = await page.evaluate(() => globalThis.soundSnapshot);
  await page.click('#stop');
  await waitStatus('stopped');
  const stopped = await page.evaluate(() => globalThis.soundSnapshot);
  await page.click('#close');
  await waitStatus('closed');
  const result = await page.evaluate(() => ({ snapshot: globalThis.soundSnapshot, failure: globalThis.soundFailureMessage,
    statuses: globalThis.soundEvents.map(e => e.status) }));
  const mediaError = await page.evaluate(() => new Promise(resolve => {
    const backend = globalThis.MagnoliaSound.createBrowserBackend();
    let timer;
    backend.listen(event => {
      if (event.type === Symbol.for('error')) {
        clearTimeout(timer);
        backend.command(Symbol.for('close'), null);
        resolve(String(event.error));
      }
    });
    timer = setTimeout(() => { backend.command(Symbol.for('close'), null); resolve('timeout'); }, 8000);
    backend.command(Symbol.for('load'), '/missing.wav');
  }));
  if (errors.length || result.failure || !mediaError.startsWith('media error ') || paused.volume !== 0.25 || !paused.muted || paused.position < 0.9 ||
      stopped.position !== 0 || !result.snapshot.closed || !result.statuses.includes('playing')) {
    throw new Error(`sound control assertion failed: ${JSON.stringify({ result, paused, stopped, mediaError, errors })}`);
  }
  console.log('PASS ' + JSON.stringify({ paused, stopped, mediaError, closed: result.snapshot.closed, browser: await browser.version() }));
} finally {
  if (browser) await browser.close();
  await new Promise(resolve => server.close(resolve));
}
