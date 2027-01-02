// Test the optional Magnolia/Voxel host on actual Chromium Canvas 2D.
const assert = require('node:assert/strict');
const {chromium} = require('playwright-core');
const url = process.argv[2];
if (!url) throw new Error('usage: node test/browser-voxel-real-host.cjs http://host:port/');
(async () => {
 const browser = await chromium.launch({executablePath:process.env.CHROMIUM_PATH || undefined, headless:true, args:['--no-sandbox','--disable-dev-shm-usage']});
 try {
  const page = await browser.newPage();
  await page.goto(url);
  const result = await page.evaluate(async () => {
   const api = (await import('./browser-voxel-web-lib.mjs')).default.api;
   const b = api.createSimulation();
   b.route('/page', '<p id="msg">old</p><script type="text/x-voxel">var name = "世界"; document.querySelector("#msg").textContent = "Hello " + name;</script>');
   const nav=b.navigate('/page'); b.pump(); await nav;
   const canvas=document.createElement('canvas'); canvas.width=240; canvas.height=100;
   const context=canvas.getContext('2d'), painted=[];
   const fillText=context.fillText.bind(context);
   context.fillText=(text,...args)=>{painted.push(text); return fillText(text,...args)};
   b.render(canvas);
   const result={line:b.snapshot().lines[0], applied:b.snapshot().scripts.applied, painted};
   b.close(); return result;
  });
  assert.equal(result.line,'Hello 世界'); assert.equal(result.applied,1);
  assert.ok(result.painted.includes('Hello 世界'));
  if (process.env.VOXEL_DEMO_ENABLED === '1') {
   await page.waitForFunction(() => document.querySelector('#state').textContent.includes('Hello Magnolia'));
   await page.fill('#url', '/voxel');
   await page.click('#go');
   await page.waitForFunction(() => document.querySelector('#state').textContent.includes('Hello from Voxel'));
  }
  console.log('browser-voxel-real-host-ok');
 } finally {await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
