// Run after bundling graph.oak and installing puppeteer-core and Chromium.
import puppeteer from 'puppeteer-core';
import http from 'node:http';
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const dir = path.dirname(fileURLToPath(import.meta.url));
const bundle = path.resolve(process.env.MG_BUNDLE || path.join(dir, '../../build/worker-graph.js'));
const html = await readFile(path.join(dir, 'index.html'));
const js = await readFile(bundle);
const server = http.createServer((req, res) => {
  if (req.url === '/' || req.url === '/index.html') {
    res.writeHead(200, { 'content-type': 'text/html; charset=utf-8' });
    res.end(html);
  } else if (req.url === '/graph.js') {
    res.writeHead(200, { 'content-type': 'text/javascript; charset=utf-8' });
    res.end(js);
  } else {
    res.writeHead(404);
    res.end();
  }
});
await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
let browser;
try {
  let executablePath = process.env.CHROME;
  let args = [];
  if (!executablePath) {
    const chromium = (await import('@sparticuz/chromium')).default;
    executablePath = await chromium.executablePath();
    args = chromium.args.filter(a => a !== '--disable-web-security');
  }
  browser = await puppeteer.launch({ executablePath, args, headless: true });
  const page = await browser.newPage();
  const errors = [];
  let failPage;
  const pageFailed = new Promise((_, reject) => { failPage = reject; });
  page.on('pageerror', error => { errors.push(error.message); failPage(error); });
  await page.goto(`http://127.0.0.1:${server.address().port}/`, { waitUntil: 'load' });
  await Promise.race([
    page.waitForFunction(() => globalThis.workerGraphResult, { timeout: 20000 }),
    pageFailed,
  ]);
  const result = await page.evaluate(() => {
    const data = document.getElementById('graph').getContext('2d').getImageData(0, 0, 320, 180).data;
    let green = 0;
    for (let i = 0; i < data.length; i += 4) {
      if (data[i + 1] > 75 && data[i + 1] - data[i] > 40 && data[i + 1] - data[i + 2] > 25 && data[i + 3] === 255) green++;
    }
    return { ...globalThis.workerGraphResult, greenPixels: green, corner: Array.from(data.slice(0, 4)) };
  });
  if (errors.length || result.version !== 3 || result.outsidePoll || result.context !== 'worker' || result.completions !== 1 ||
      JSON.stringify(result.values) !== '[30,38,25,41,33]' || result.greenPixels < 40 ||
      JSON.stringify(result.corner) !== '[6,10,18,255]') {
    throw new Error(`worker graph assertion failed: ${JSON.stringify({ result, errors })}`);
  }
  console.log('PASS ' + JSON.stringify({ ...result, browser: await browser.version() }));
} finally {
  if (browser) await browser.close();
  await new Promise(resolve => server.close(resolve));
}
