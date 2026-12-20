// harness.mjs -- serve this directory and drive it in headless Chrome,
// printing the page console and checking the paint worklet + service worker.
//
//   magnolia build --entry contexts.oak --output contexts.js --web
//   npm i puppeteer-core @sparticuz/chromium   (or set CHROME=/path/to/chrome)
//   node harness.mjs
import puppeteer from 'puppeteer-core';
import http from 'node:http';
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const dir = path.dirname(fileURLToPath(import.meta.url));
const types = { '.html': 'text/html', '.js': 'text/javascript' };
const server = http.createServer((req, res) => {
	const file = path.join(dir, decodeURIComponent(new URL(req.url, 'http://x').pathname));
	if (!file.startsWith(dir) || !fs.existsSync(file) || fs.statSync(file).isDirectory()) {
		res.writeHead(404);
		return res.end();
	}
	res.writeHead(200, {
		'content-type': types[path.extname(file)] || 'application/octet-stream',
		// cross-origin isolation: SharedArrayBuffer / Atomics
		'cross-origin-opener-policy': 'same-origin',
		'cross-origin-embedder-policy': 'require-corp',
		'cache-control': 'no-store',
	});
	fs.createReadStream(file).pipe(res);
});
await new Promise((r) => server.listen(0, '127.0.0.1', r));
const base = 'http://127.0.0.1:' + server.address().port;

let executablePath = process.env.CHROME;
let args = [];
if (!executablePath) {
	const chromium = (await import('@sparticuz/chromium')).default;
	executablePath = await chromium.executablePath();
	// --disable-web-security also turns off cross-origin isolation, which
	// would hide SharedArrayBuffer behind crossOriginIsolated === false
	args = chromium.args.filter((a) => a !== '--disable-web-security');
}
const browser = await puppeteer.launch({ executablePath, args, headless: true });
const page = await browser.newPage();
let done;
const finished = new Promise((r) => (done = r));
page.on('console', (m) => {
	const t = m.text().replace(/\n$/, '');
	console.log(t);
	if (t === 'done') done();
});
page.on('pageerror', (e) => console.log('[pageerror] ' + e.message));
await page.goto(base + '/index.html');
await Promise.race([finished, new Promise((r) => setTimeout(r, 30000))]);

const png = await (await page.$('#p')).screenshot({ encoding: 'base64' });
const px = await page.evaluate(async (b64) => {
	const img = new Image();
	img.src = 'data:image/png;base64,' + b64;
	await img.decode();
	const c = new OffscreenCanvas(img.width, img.height);
	const g = c.getContext('2d');
	g.drawImage(img, 0, 0);
	return Array.from(g.getImageData(img.width >> 1, img.height >> 1, 1, 1).data);
}, png);
console.log('paint worklet pixel ' + JSON.stringify(px));
const sw = await page.evaluate(async () => {
	for (let i = 0; i < 50 && !navigator.serviceWorker.controller; i++) await new Promise((r) => setTimeout(r, 100));
	return navigator.serviceWorker.controller ? (await fetch('/mg-hello')).text() : 'not controlled';
});
console.log('service worker fetch: ' + sw);
await browser.close();
server.close();
