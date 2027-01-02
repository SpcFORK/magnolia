// Independently decode the generated PNG vectors with Chromium's Canvas.
// Transparent RGB is intentionally not compared: Canvas premultiplication
// discards it. Partially transparent RGB may round by one on readback.
const assert = require('node:assert/strict');
const {execFileSync} = require('node:child_process');
const {chromium} = require('playwright-core');
const vectors = JSON.parse(execFileSync('python3', ['test/tooling/generate-png-conformance.py', '--oracle-json'], {encoding:'utf8'}));
(async () => {
  const browser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH || undefined, headless:true, args:['--no-sandbox','--disable-dev-shm-usage']});
  try {
    const page = await browser.newPage();
    for (const vector of vectors) {
      const actual = await page.evaluate(async b64 => {
        const image = new Image(); image.src = 'data:image/png;base64,' + b64; await image.decode();
        const canvas = document.createElement('canvas'); canvas.width = image.width; canvas.height = image.height;
        const ctx = canvas.getContext('2d'); ctx.drawImage(image, 0, 0);
        return {width:image.width, height:image.height, bytes:[...ctx.getImageData(0,0,image.width,image.height).data]};
      }, vector.png);
      assert.equal(actual.width, 3, vector.name); assert.equal(actual.height, 5, vector.name);
      vector.pixels.forEach((pixel, i) => {
        const alpha = (pixel >>> 24) & 255;
        assert.equal(actual.bytes[4*i+3], alpha, `${vector.name} pixel ${i} alpha`);
        if (alpha) for (let c=0; c<3; c++) {
          const expected = (pixel >>> (16-8*c)) & 255;
          assert.ok(Math.abs(actual.bytes[4*i+c] - expected) <= 1, `${vector.name} pixel ${i} channel ${c}`);
        }
      });
    }
    console.log(`png-chromium-oracle-ok ${vectors.length} images`);
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exitCode=1; });
