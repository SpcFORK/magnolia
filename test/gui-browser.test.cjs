'use strict';
// Run only the repository's trusted generated Oak fixture; this is not a sandbox.
const assert = require('node:assert/strict');
const { chromium } = require('playwright-core');
const projectFile = require('../tools/trusted-project-file.cjs');
const bundle = projectFile('tmp/gui-browser-current.js', '.js', 'GUI test bundle');
(async () => {
 const browser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH || undefined,
  headless: true, args: ['--no-sandbox', '--disable-dev-shm-usage', '--enable-unsafe-swiftshader']});
 try {
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  await page.addInitScript(() => {
   globalThis.guiTextCalls = [];
   const fillText = CanvasRenderingContext2D.prototype.fillText;
   CanvasRenderingContext2D.prototype.fillText = function(text, ...args) {
    globalThis.guiTextCalls.push(text);
    return fillText.call(this, text, ...args);
   };
  });
  await page.goto('about:blank');
  await page.addScriptTag({path: bundle});
  assert.equal(await page.evaluate(() => String(globalThis.guiWebGLTests)), 'Symbol(ok)', 'Oak Canvas/WebGL suite passed in Chromium');
  assert.equal(await page.evaluate(() => String(globalThis.guiInvalidPosition?.type)), 'Symbol(error)');
  assert.equal(await page.evaluate(() => String(globalThis.guiTestWindow?.type)), 'Symbol(ok)');
  assert.equal(await page.evaluate(() => String(globalThis.guiDesignWindow?.type)), 'Symbol(ok)');
  await page.waitForFunction(() => globalThis.guiTestFrames >= 2 && globalThis.guiDesignFrames >= 2);
  const canvases = page.locator('canvas');
  assert.equal(await canvases.count(), 2);
  const canvas = canvases.nth(0);
  const design = canvases.nth(1);
  assert.deepEqual(await design.evaluate(c => {
   const r = c.getBoundingClientRect(); return [r.left, r.top];
  }), [250, 100], 'initial coordinates move the actual canvas');
  const pixels = await canvas.evaluate(c => {
   const ctx = c.getContext('2d');
   return [[2, 2], [9, 9], [17, 17], [20, 20]].map(([x, y]) => Array.from(ctx.getImageData(x, y, 1, 1).data));
  });
  assert.deepEqual(pixels, [[255, 0, 0, 255], [0, 0, 255, 255], [255, 0, 0, 255], [0, 255, 0, 255]]);
  assert.ok(await page.evaluate(() => globalThis.guiTextCalls.includes('世界')));
  const designPixels = await design.evaluate(c => {
   const ctx = c.getContext('2d');
   return [[0, 1], [6, 1]].map(([x, y]) => Array.from(ctx.getImageData(x, y, 1, 1).data));
  });
  assert.deepEqual(designPixels, [[0, 0, 0, 0], [0, 255, 0, 255]]);
  await design.click({position: {x: 14, y: 9}});
  await page.waitForFunction(() => globalThis.guiDesignMouse?.join(',') === '3,3');
  await page.evaluate(() => { globalThis.guiDesignMouse = null; });
  await design.evaluate(c => {
   const r = c.getBoundingClientRect();
   c.dispatchEvent(new PointerEvent('pointerdown', {clientX: r.left + 4.5, clientY: r.top + 9, button: 0, buttons: 1}));
  });
  await page.waitForFunction(() => globalThis.guiDesignMouse?.join(',') === '-1,3');
  await design.dispatchEvent('wheel', {deltaY: -48, deltaMode: 0});
  await page.waitForFunction(() => globalThis.guiDesignWheel === 48);
  await page.evaluate(() => { globalThis.guiDesignResize(); });
  await page.waitForFunction(() => {
   const c = document.querySelectorAll('canvas')[1];
   return c.width === 80 && c.height === 40 && c.getContext('2d').getImageData(21, 1, 1, 1).data[1] === 255 &&
    globalThis.guiDesignResizeEvent?.join(',') === '10,10';
  });
  assert.deepEqual(await design.evaluate(c => Array.from(c.getContext('2d').getImageData(10, 1, 1, 1).data)), [0, 0, 0, 0]);
  await page.evaluate(() => { globalThis.guiDesignMouse = null; });
  await design.click({position: {x: 32, y: 12}});
  await page.waitForFunction(() => globalThis.guiDesignMouse?.join(',') === '3,3');
  const bounds = () => design.evaluate(c => { const r = c.getBoundingClientRect(); return [r.left, r.top]; });
  assert.equal(await page.evaluate(() => String(guiDesignMove(55, 65).type)), 'Symbol(ok)');
  assert.deepEqual(await bounds(), [55, 65], 'move changes the canvas position');
  assert.equal(await page.evaluate(() => String(guiDesignMove('bad', 20).type)), 'Symbol(error)');
  assert.deepEqual(await bounds(), [55, 65], 'invalid move leaves the canvas in place');
  assert.deepEqual(await page.evaluate(() => { const s = guiDesignScreen(); return [s.width, s.height]; }),
   await page.evaluate(() => [innerWidth, innerHeight]));
  const center = await page.evaluate(() => [Math.trunc((innerWidth - 80) / 2), Math.trunc((innerHeight - 40) / 2)]);
  assert.deepEqual(await page.evaluate(() => { const p = guiDesignCenterInfo(); return [p.x, p.y]; }), center);
  assert.equal(await page.evaluate(() => String(guiDesignCenter().type)), 'Symbol(ok)');
  assert.deepEqual(await bounds(), center);
  assert.equal(await page.evaluate(() => String(guiDesignPosition().type)), 'Symbol(ok)');
  assert.deepEqual(await bounds(), [12, 12]);
  await page.evaluate(() => { globalThis.guiDesignMouse = null; });
  await design.click({position: {x: 32, y: 12}});
  await page.waitForFunction(() => globalThis.guiDesignMouse?.join(',') === '3,3');
  await canvas.focus();
  await page.keyboard.press('a');
  await page.waitForFunction(() => document.querySelectorAll('canvas').length === 1);
  await page.evaluate(() => { globalThis.guiDesignClose(); });
  await page.waitForFunction(() => document.querySelectorAll('canvas').length === 0);
  assert.deepEqual(await page.evaluate(() => [String(globalThis.guiTestEvent), String(globalThis.guiTestKey)]), ['Symbol(keydown)', 'a']);
  assert.deepEqual(errors, []);
  console.log('GUI browser presentation and input passed');
 } finally { await browser.close(); }
})().catch(e => { console.error(e); process.exitCode = 1; });
