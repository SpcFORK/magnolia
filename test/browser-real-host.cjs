// Real Chromium canvas and ES-module integration; serve the built sample first.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require('playwright-core');
const url = process.argv[2];
if (!url) throw new Error('usage: node test/browser-real-host.cjs http://host:port/');
(async () => {
 // A sandboxed frame has an opaque origin. Fail immediately with an actionable
 // server-configuration error rather than timing out waiting for its modules.
 for (const module of ['browser-demo.js?module=1', 'browser-web-lib.mjs']) {
  const response = await fetch(new URL(module, url), {headers:{Origin:'null'}});
  const allowOrigin = response.headers.get('access-control-allow-origin');
  assert.ok(response.ok && (allowOrigin === '*' || allowOrigin === 'null'),
   `${module} must return a successful response with CORS for Origin: null; serve with tools/browser-demo.py`);
 }
 const chromiumBrowser = await chromium.launch({executablePath: process.env.CHROMIUM_PATH || undefined, headless:true, args:['--no-sandbox','--disable-dev-shm-usage']});
 try {
  const page = await chromiumBrowser.newPage();
  const errors = []; page.on('pageerror', e => errors.push(e.message));
  await page.addInitScript(() => {
   globalThis.canvasText = []; globalThis.canvasStyles = [];
   const fillText = CanvasRenderingContext2D.prototype.fillText;
   CanvasRenderingContext2D.prototype.fillText = function(text, ...args) { globalThis.canvasText.push(text); globalThis.canvasStyles.push([text, this.fillStyle]); return fillText.call(this, text, ...args); };
  });
  await page.route('**/browser-web-lib.mjs', route => route.fulfill({status:404, body:'missing'}));
  await page.goto(url);
  await page.locator('#startup-error').waitFor({state:'visible'});
  assert.match(await page.locator('#startup-error').textContent(), /python3 tools\/browser-demo\.py/);
  assert.equal(await page.locator('#go').isDisabled(), true);
  await page.unroute('**/browser-web-lib.mjs');
  await page.route('**/browser-web-lib.mjs', route => route.fulfill({status:200, contentType:'text/javascript', body:'// wrong bundle'}));
  await page.goto(url);
  await page.locator('#startup-error').waitFor({state:'visible'});
  await page.unroute('**/browser-web-lib.mjs');
  await page.goto(url);
  await page.waitForFunction(() => {
   try {
    const state=JSON.parse(document.querySelector('#state').textContent);
    return state.images[0]?.status === 'ready' && globalThis.canvasText.includes('Hello Magnolia') &&
     globalThis.canvasText.includes('[1] next page') && globalThis.canvasText.includes('DOM script updated this text');
   } catch (_) { return false; }
  });
  assert.equal(await page.locator('#startup-error').isHidden(), true);
  assert.equal(await page.locator('iframe').count(), 0);
  // Exercise Magnolia source and an explicitly registered host adapter on a
  // real Canvas, independently of the demo's current navigation state.
  const languages = await page.evaluate(async () => {
   const api = (await import('./browser-web-lib.mjs')).default.api;
   const b = api.createSimulation();
   b.route('/oak', `<p id="g">old</p><script type="text/x-magnolia">who := '世界'
document.querySelector('#g').textContent <- 'Hello ' + who</script>`);
   let nav = b.navigate('/oak'); b.pump(); await nav;
   const first = b.snapshot();
   const canvas = document.createElement('canvas'); canvas.width=180; canvas.height=100;
   b.render(canvas);
   b.registerScript('text/x-host', (source, attrs) => ({actions:[{selector:attrs.target,text:source+' ✓'}]}));
   b.route('/host', '<p id="g">old</p><script type="text/x-host" data-target="#g">你好</script>');
   nav = b.navigate('/host'); b.pump(); await nav; b.render(canvas);
   const second = b.snapshot(); b.close();
   return [first.lines[0], first.scripts.applied, second.lines[0], second.scripts.applied];
  });
  assert.deepEqual(languages, ['Hello 世界',1,'你好 ✓',1]);
  assert.ok(await page.evaluate(() => globalThis.canvasText.includes('Hello 世界') && globalThis.canvasText.includes('你好 ✓')));

  assert.equal(await page.evaluate(() => Object.hasOwn(globalThis, 'MagnoliaBrowser')), false);
  assert.ok(await page.evaluate(() => globalThis.canvasText.includes('Hello Magnolia')));
  assert.ok(await page.evaluate(() => globalThis.canvasText.includes('[1] next page')));
  assert.ok(await page.evaluate(() => globalThis.canvasStyles.some(([text, color]) => text === 'DOM script updated this text' && color === '#d80000')));
  assert.equal(await page.evaluate(() => globalThis.canvasText.includes('Hidden example')), false);
  assert.equal(await page.evaluate(() => globalThis.canvasText.includes('Before script')), false);
  let picture = await page.evaluate(async () => {
   const b = (await import('./browser-demo.js?module=1')).getBrowser();
   const c = document.querySelector('#screen'); const list = b.drawList(c.width,c.height);
   const image = list.images[0];
   return {links:list.links, size:[image.width,image.height], pixel:[...c.getContext('2d').getImageData(image.x,image.y,1,1).data], farPixel:[...c.getContext('2d').getImageData(image.x+47,image.y+47,1,1).data], background:[...c.getContext('2d').getImageData(630,310,1,1).data]};
  });
  assert.deepEqual(picture.size, [48,48]);
  assert.deepEqual(picture.pixel, [255,0,0,255]);
  assert.deepEqual(picture.farPixel, [255,0,0,255]);
  assert.deepEqual(picture.background, [234,245,251,255]);
  assert.equal(picture.links[0].index, 0);
  await page.locator('#screen').click({position:{x:picture.links[0].x+2,y:picture.links[0].y+2}});
  await page.waitForFunction(() => { try { return JSON.parse(document.querySelector('#state').textContent).url === '/next'; } catch (_) { return false; } });
  await page.waitForFunction(() => globalThis.canvasText.includes('Page two'));
  assert.ok(await page.evaluate(() => globalThis.canvasText.includes('Page two')));
  // Back and Forward in the canvas are retained app/UI controls.
  async function clickControl(action) {
   const region = await page.evaluate(async action => {
    const b = (await import('./browser-demo.js?module=1')).getBrowser();
    const c = document.querySelector('#screen');
    return b.drawList(c.width,c.height).controls.find(x => x.action === action);
   }, action);
   assert.ok(region);
   await page.locator('#screen').click({position:{x:region.x + region.width/2,y:region.y + region.height/2}});
  }
  await clickControl('back');
  await page.waitForFunction(() => { try { return JSON.parse(document.querySelector('#state').textContent).url === '/index'; } catch (_) { return false; } });
  await clickControl('forward');
  await page.waitForFunction(() => { try { return JSON.parse(document.querySelector('#state').textContent).url === '/next'; } catch (_) { return false; } });
  await page.locator('#url').fill('/long'); await page.locator('#go').click();
  await page.waitForFunction(() => {try {return JSON.parse(document.querySelector('#state').textContent).url === '/long';} catch (_) {return false;}});
  const metrics = () => page.evaluate(async () => {
   const b = (await import('./browser-demo.js?module=1')).getBrowser(), c = document.querySelector('#screen');
   return b.drawList(c.width,c.height).scroll;
  });
  let scroll = await metrics();
  assert.ok(scroll.max > 0); assert.ok(scroll.scrollbar); assert.equal(scroll.offset, 0);
  const box = await page.locator('#screen').boundingBox();
  await page.mouse.move(box.x+200,box.y+100); await page.mouse.wheel(0, 90);
  await page.waitForFunction(() => {try {return JSON.parse(document.querySelector('#state').textContent).scroll > 0;} catch (_) {return false;}});
  scroll = await metrics(); assert.ok(scroll.offset > 0); assert.ok(scroll.scrollbar.thumbY > 48);
  // Drag the thumb to the end and check the image that begins below the fold.
  const bar = scroll.scrollbar;
  await page.mouse.move(box.x+1+bar.x+bar.width/2,box.y+1+bar.thumbY+bar.thumbHeight/2);
  await page.mouse.down();
  await page.mouse.move(box.x+1+bar.x+bar.width/2,box.y+1+bar.y+bar.height-1,{steps:5});
  await page.mouse.up();
  scroll = await metrics(); assert.equal(scroll.offset, scroll.max);
  const scrolledImage = await page.evaluate(async () => {
   const b=(await import('./browser-demo.js?module=1')).getBrowser(), c=document.querySelector('#screen');
   const image=b.drawList(c.width,c.height).images[0];
   return image && [...c.getContext('2d').getImageData(image.x,image.y,1,1).data];
  });
  assert.deepEqual(scrolledImage, [255,0,0,255]);
  await page.locator('#simulation').click();
  await page.waitForFunction(() => { try { return JSON.parse(document.querySelector('#state').textContent).url === '/index'; } catch (_) { return false; } });
  const headers = {'access-control-allow-origin':'*'};
  await page.route('https://example.invalid/page', route => route.fulfill({status:200,headers:{...headers,'content-type':'text/html'},body:'<title>Remote</title><p>Fetched canvas content</p><img src="/pixel.png">'}));
  // Hold the image until after navigation resolves, to prove that completion
  // redraws the canvas rather than requiring another navigation or manual render.
  let fulfillImage; const imageRequested = new Promise(resolve => { fulfillImage = resolve; });
  let releaseImage; const released = new Promise(resolve => { releaseImage = resolve; });
  await page.route('https://example.invalid/pixel.png', async route => {
   fulfillImage(); await released;
   await route.fulfill({status:200,headers:{...headers,'content-type':'image/png'},body:fs.readFileSync(path.join(__dirname,'fixtures/foreign-indexed.png'))});
  });
  await page.locator('#network').click(); await page.locator('#url').fill('https://example.invalid/page'); await page.locator('#go').click();
  await imageRequested;
  await page.waitForFunction(() => {try {return JSON.parse(document.querySelector('#state').textContent).status === 'ready';} catch (_) {return false;}});
  assert.ok(await page.evaluate(() => globalThis.canvasText.includes('Fetched canvas content')));
  releaseImage();
  await page.waitForFunction(() => {
   try { return JSON.parse(document.querySelector('#state').textContent).images[0]?.status === 'ready'; }
   catch (_) { return false; }
  });
  picture = await page.evaluate(async () => {
   const b = (await import('./browser-demo.js?module=1')).getBrowser(), c = document.querySelector('#screen');
   const image = b.drawList(c.width,c.height).images[0];
   return [...c.getContext('2d').getImageData(image.x,image.y,1,1).data];
  });
  assert.deepEqual(picture,[255,0,0,255]);
  // Actual Canvas pixels agree with the portable RGBA-over-body-color path.
  const rgbaBytes = [...fs.readFileSync(path.join(__dirname,'fixtures/browser-rgba.png'))];
  const blended = await page.evaluate(async bytes => {
   const api = (await import('./browser-web-lib.mjs')).default.api;
   const b = api.createSimulation();
   b.route('/rgba', '<body style="background-color:#00f"><p>RGBA</p><img src="/rgba.png" width="4" height="2"></body>');
   b.routeBytes('/rgba.png',Uint8Array.from(bytes),'image/png');
   const nav=b.navigate('/rgba'); b.pump(); await nav; b.pump();
   const c=document.createElement('canvas'); c.width=128; c.height=128; b.render(c);
   const img=b.drawList(128,128).images[0];
   const pixels=[...c.getContext('2d').getImageData(img.x,img.y,4,1).data];
   b.close(); return pixels;
  },rgbaBytes);
  assert.deepEqual(blended,[128,0,127,255,128,0,127,255,0,0,255,255,0,0,255,255]);
  // Decode a JFIF resource through Magnolia, then compare every output
  // pixel with Chromium's independent decoder. No host image element is used
  // to produce Magnolia's pixels.
  for (const fixture of ['browser-baseline.jpg','browser-jpeg-444.jpg']) {
   const jpegBytes = [...fs.readFileSync(path.join(__dirname,'fixtures',fixture))];
   const jpegResult = await page.evaluate(async bytes => {
    const api = (await import('./browser-web-lib.mjs')).default.api;
    const b = api.createSimulation();
    b.route('/jpeg', '<p>JPEG</p><img src="/image">');
    b.routeBytes('/image',Uint8Array.from(bytes),'application/octet-stream');
    const nav=b.navigate('/jpeg'); b.pump(); await nav; b.pump();
    const canvas=document.createElement('canvas'); canvas.width=128; canvas.height=128; b.render(canvas);
    const resource=b.snapshot().images[0], img=b.drawList(128,128).images[0];
    const actual=[...canvas.getContext('2d').getImageData(img.x,img.y,img.width,img.height).data];
    const bitmap=await createImageBitmap(new Blob([Uint8Array.from(bytes)], {type:'image/jpeg'}));
    const oracle=document.createElement('canvas'); oracle.width=bitmap.width; oracle.height=bitmap.height;
    const ctx=oracle.getContext('2d'); ctx.drawImage(bitmap,0,0);
    const expected=[...ctx.getImageData(0,0,bitmap.width,bitmap.height).data];
    bitmap.close(); b.close(); return {resource,actual,expected};
   }, jpegBytes);
   assert.equal(jpegResult.resource.status, 'ready', fixture);
   assert.deepEqual(jpegResult.actual, jpegResult.expected, fixture);
  }
  assert.deepEqual(errors, []);
  // The demo itself may be embedded; the drawing surface is still its canvas.
  const outer = await chromiumBrowser.newPage(); const outerErrors = [];
  outer.on('pageerror', e => outerErrors.push(e.message));
  await outer.addInitScript(() => Object.defineProperty(globalThis, 'MagnoliaBrowser', {configurable:true,get(){throw new Error('global API accessed');}}));
  const empty = new URL('__iframe_test',url).href;
  await outer.route(empty, route => route.fulfill({status:200,contentType:'text/html',body:'<!doctype html><body></body>'}));
  await outer.goto(empty);
  await outer.evaluate(src => {const f=document.createElement('iframe'); f.id='outer-demo'; f.setAttribute('sandbox','allow-scripts'); f.src=src; document.body.append(f);},url);
  const embedded = outer.frameLocator('#outer-demo');
  await embedded.locator('#screen').waitFor({state:'visible', timeout:30000});
  await embedded.locator('#state').getByText('Hello Magnolia', {exact:false}).waitFor();
  assert.equal(await embedded.locator('iframe').count(),0);
  assert.equal(await embedded.locator('html').evaluate(() => window.origin),'null');
  assert.deepEqual(outerErrors,[]);
  await outer.close();
  console.log('browser-real-host-ok');
 } finally { await chromiumBrowser.close(); }
})().catch(error => { console.error(error); process.exitCode=1; });
