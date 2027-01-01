// Browser-like VM test for the generated Magnolia gui-web browser library.
// node:vm is not a security sandbox; only run trusted generated bundles.
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const { TextEncoder, TextDecoder } = require('node:util');
const path = require('node:path');
const bundle = process.argv[2];
if (!bundle) throw new Error('usage: node --experimental-vm-modules test/browser-web.test.cjs bundle.mjs');
const projectFile = require('../tools/trusted-project-file.cjs');
const bundlePath = projectFile(bundle, '.mjs', 'bundle');
let requests = [];
const context = vm.createContext({
  TextEncoder, TextDecoder, URL, console, setTimeout, clearTimeout, setInterval, clearInterval,
  fetch: async (url, options) => {
    requests.push([url, options.method]);
    const bytes = new TextEncoder().encode('<title>Network</title><p>Fetched</p>');
    return { type: 'basic', status: 200, headers: {forEach: f => f('text/html', 'content-type')}, arrayBuffer: async () => bytes.buffer };
  }
});
const source = fs.readFileSync(bundlePath, 'utf8');

function assertTrustedBundleSource(filePath, code) {
  if (!path.isAbsolute(filePath)) throw new Error('bundle path must be absolute');
  if (path.extname(filePath) !== '.mjs') throw new Error('bundle must be a .mjs file');
  const st = fs.statSync(filePath);
  if (!st.isFile()) throw new Error('bundle path must reference a file');
  if (typeof code !== 'string') throw new Error('bundle source must be text');

  // Browser-like generated bundle should not access Node/process internals.
  const forbidden = [
    /\bprocess\b/,
    /\brequire\s*\(/,
    /\bimport\s+['"]node:/,
    /\bimport\s*\(\s*['"]node:/
  ];
  if (forbidden.some((re) => re.test(code))) {
    throw new Error('bundle contains forbidden host runtime access');
  }
}

assertTrustedBundleSource(bundlePath, source);

async function load(context) {
  const module = new vm.SourceTextModule(source, {context, identifier: bundlePath});
  await module.link(() => { throw new Error('unexpected module import'); });
  await module.evaluate({timeout: 30000});
  assert.equal(context.MagnoliaBrowser, undefined);
  return module.namespace.default.api;
}
(async () => {
  const api = await load(context);
  const b = api.createSimulation();
  assert.equal(b.route('/a', '<title>Café</title><p>héllo <a href="/b">next</a></p>').type, 'ok');
  b.route('/b', '<p>Second</p>');
  const first = b.navigate('/a'); assert.equal(b.snapshot().status, 'loading'); b.pump();
  assert.equal((await first).type, 'ok');
  const state = b.snapshot(); assert.equal(state.title, 'Café'); assert.equal(state.lines[0], 'héllo next');
  b.route('/lang', `<p id="msg">old</p><script type="text/x-magnolia">who := '世界'
document.querySelector('#msg').textContent <- 'Hello ' + who</script>`);
  const lang = b.navigate('/lang'); b.pump(); await lang;
  assert.equal(b.snapshot().lines[0], 'Hello 世界');
  assert.equal(b.snapshot().scripts.applied, 1);
  assert.throws(() => b.registerScript('text/x-host', null), /Expected a function/);
  let observed;
  assert.equal(b.registerScript('text/x-host', (source, attrs) => {
    observed = [source, attrs.target];
    return {actions: [{selector: attrs.target, text: source + ' ✓'}]};
  }).type, 'ok');
  b.route('/host-lang', '<p id="msg">old</p><script type="text/x-host" data-target="#msg">你好</script>');
  const hostLang = b.navigate('/host-lang'); b.pump(); await hostLang;
  assert.deepEqual(observed, ['你好', '#msg']);
  assert.equal(b.snapshot().lines[0], '你好 ✓');
  assert.equal(b.registerScript('text/x-throw', () => { throw new Error('host failure'); }).type, 'ok');
  b.route('/throw', '<p id="msg">safe</p><script type="text/x-throw">x</script>');
  const throws = b.navigate('/throw'); b.pump(); assert.equal((await throws).type, 'ok');
  assert.equal(b.snapshot().lines[0], 'safe'); assert.equal(b.snapshot().scripts.skipped, 1);
  assert.equal(b.registerScript('text/x-atomic', () => ({actions:[{selector:'#msg',text:'wrong'}, {selector:'#missing',text:'wrong'}]})).type, 'ok');
  b.route('/atomic', '<p id="msg">safe</p><script type="text/x-atomic">x</script>');
  const atomic = b.navigate('/atomic'); b.pump(); await atomic;
  assert.equal(b.snapshot().lines[0], 'safe'); assert.equal(b.snapshot().scripts.skipped, 1);
  // Repeated draws must not expose cached flow rows, and resizing, scrolling,
  // navigation and asynchronous resource completion must remain observable.
  b.route('/cache-a', '<style>.red{color:red}</style><p class="red">First cached page</p>' + '<p>Long line of content here</p>'.repeat(15));
  let cacheNav = b.navigate('/cache-a'); b.pump(); await cacheNav;
  const firstDraw = b.drawList(160, 100);
  const firstJSON = JSON.stringify(firstDraw);
  assert.equal(JSON.stringify(b.drawList(160, 100)), firstJSON);
  firstDraw.value[0].color = 0;
  assert.equal(JSON.stringify(b.drawList(160, 100)), firstJSON);
  const wide = JSON.stringify(b.drawList(280, 100));
  assert.equal(JSON.stringify(b.drawList(280, 100)), wide);
  assert.equal(JSON.stringify(b.drawList(160, 100)), firstJSON);
  assert.ok(b.drawList(160, 100).scroll.max > 0);
  b.scrollTo(36);
  assert.equal(b.drawList(160, 100).scroll.offset, 36);
  b.route('/cache-b', '<style>p{color:blue}</style><p>Second page</p>');
  cacheNav = b.navigate('/cache-b'); b.pump(); await cacheNav;
  const afterNavigation = b.drawList(160, 100);
  assert.equal(afterNavigation.scroll.offset, 0);
  assert.ok(JSON.stringify(afterNavigation).includes('Second page'));
  assert.ok(!JSON.stringify(afterNavigation).includes('First cached page'));
  const backToA = b.navigate('/a'); b.pump(); await backToA;
  const calls = [];
  const canvas = {width: 200, height: 100, getContext: () => ({fillRect: (...x) => calls.push(['rect', ...x]), fillText: (...x) => calls.push(['text', ...x])})};
  assert.equal(b.render(canvas).type, 'ok'); assert.equal(calls[2][1], 'héllo next');
  const regions = b.drawList(200, 100).links;
  assert.equal(regions.length, 1); assert.equal(regions[0].index, 0);
  assert.equal(b.drawList(10, 100).links.length, 0);
  const next = b.openLink(0); b.pump(); assert.equal((await next).type, 'ok'); assert.equal(b.snapshot().url, '/b');
  const back = b.back(); b.pump(); assert.equal((await back).type, 'ok'); assert.equal(b.snapshot().url, '/a');
  b.route('/pictures', '<p>Picture</p><img src="red.png">');
  const png = new Uint8Array(fs.readFileSync(path.join(__dirname, 'fixtures/foreign-indexed.png')));
  b.routeBytes('/red.png', png, 'image/png');
  const changes = [];
  assert.throws(() => b.onChange(1), /Expected a function or null/);
  assert.equal(b.onChange(event => changes.push(event)).type, 'ok');
  const picture = b.navigate('/pictures'); b.pump(); await picture;
  assert.equal(b.snapshot().images[0].status, 'loading');
  assert.equal(b.drawList(200, 100).images.length, 0); // caches rows before decode
  b.pump();
  assert.equal(b.snapshot().images[0].status, 'ready');
  assert.equal(b.drawList(200, 100).images.length, 1); // resource extent is fresh
  assert.equal(changes.length, 1); assert.equal(changes[0].src, 'red.png'); assert.equal(changes[0].status, 'ready');
  b.onChange(null);
  const painted = [];
  const imageCanvas = {width:200,height:100,ownerDocument:{createElement: () => ({getContext: () => ({createImageData:(w,h)=>({data:new Uint8ClampedArray(w*h*4)}),putImageData: image=>painted.push([...image.data])})})},getContext: () => ({fillRect(){},fillText(){},drawImage(){painted.push('draw')}})};
  assert.equal(b.render(imageCanvas).type, 'ok');
  assert.deepEqual(painted, [[255,0,0,255], 'draw']);
  assert.equal(b.dom().value.children[1].tag, 'img');
  b.route('/rgba-page', '<p>RGBA</p><img src="/rgba.png">');
  b.routeBytes('/rgba.png', new Uint8Array(fs.readFileSync(path.join(__dirname, 'fixtures/browser-rgba.png'))), 'image/png');
  const rgbaNav = b.navigate('/rgba-page'); b.pump(); await rgbaNav; b.pump();
  assert.deepEqual(Array.from(b.resources()[0].pixels), [2164195328, 255]);
  painted.length = 0;
  assert.equal(b.render(imageCanvas).type, 'ok');
  assert.deepEqual(painted, [[255,127,127,255,255,255,255,255], 'draw']);
  b.route('/jpeg-page', '<p>JPEG</p><img src="/photo">');
  b.routeBytes('/photo', new Uint8Array(fs.readFileSync(path.join(__dirname,'fixtures/browser-baseline.jpg'))), 'application/octet-stream');
  const jpegNav = b.navigate('/jpeg-page'); b.pump(); await jpegNav; b.pump();
  assert.equal(b.snapshot().images[0].status, 'ready');
  assert.deepEqual([b.resources()[0].width,b.resources()[0].height],[16,8]);
  assert.equal(b.resources()[0].pixels[0], 4293075491);
  // A huge requested image is cropped and bounded before allocating pixels.
  b.route('/large', '<img src="/red.png" width="4096" height="4096">');
  const largeNav = b.navigate('/large'); b.pump(); await largeNav; b.pump();
  const large = b.drawList(400, 400).images[0];
  assert.equal(large.layoutWidth, 4096); assert.equal(large.layoutHeight, 4096);
  assert.equal(large.width, 380); assert.equal(large.height, 172);
  assert.ok(large.pixels.length <= 65536); assert.equal(large.pixels[large.pixels.length - 1], 4294901760);
  b.close();
  const network = api.createNetwork();
  assert.equal((await network.navigate('https://example.invalid/page')).type, 'ok');
  assert.equal(network.snapshot().title, 'Network');
  assert.equal(requests.length, 1); assert.equal(requests[0][0], 'https://example.invalid/page'); assert.equal(requests[0][1], 'GET');
  network.close();
  // A browser-like host without fetch must settle with an error, not hang.
  const noFetch = vm.createContext({TextEncoder, TextDecoder, URL, console, setTimeout, clearTimeout, setInterval, clearInterval});
  const unavailable = (await load(noFetch)).createNetwork();
  const noFetchResult = await Promise.race([
    unavailable.navigate('https://example.invalid/'),
    new Promise((_, reject) => setTimeout(() => reject(new Error('missing-fetch navigation did not settle')), 2000))
  ]);
  assert.equal(noFetchResult.type, 'error'); unavailable.close();
  console.log('browser-web-ok');
})().catch(err => { console.error(err); process.exitCode = 1; });
