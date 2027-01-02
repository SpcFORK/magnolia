// Import the API explicitly: the sample never depends on a parent/global API.
let browser = null;
let browserApi = null;
export function getBrowser() { return browser; }
export function getBrowserApi() { return browserApi; }

async function initialize() {
 try {
  const library = await import('./browser-web-lib.mjs');
  browserApi = library.default && library.default.api;
  if (!browserApi || typeof browserApi.createSimulation !== 'function' || typeof library.default.schedule !== 'function') throw new Error('missing browser API export');
  const schedule = library.default.schedule;
  let simulated = true;
  const address = document.querySelector('#url');
  const canvas = document.querySelector('#screen');
  const state = document.querySelector('#state');
  let linkRegions = [];
  let controls = [];
  let scrolling = null;
  let drag = null;
  let redrawQueued = false;
  function requestDraw() {
   if (redrawQueued) return;
   redrawQueued = true;
   schedule(() => { redrawQueued = false; draw(); });
  }
  function draw() {
   const result = browser.render(canvas);
   const snapshot = browser.snapshot();
   state.textContent = JSON.stringify(snapshot, null, 2);
   const list = browser.drawList(canvas.width, canvas.height);
   linkRegions = result.type === 'ok' && list.type === 'ok' ? list.links : [];
   controls = list.type === 'ok' ? list.controls : [];
   scrolling = list.type === 'ok' ? list.scroll : null;
   if (result.type !== 'ok') state.textContent += '\n' + JSON.stringify(result);
  }
  function installFixtures() {
   browser.routeBytes('/red.png', Uint8Array.from(atob('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAMAAAAoyzS7AAAAA1BMVEX/AAAZ4gk3AAAACklEQVR4nGNgAAAAAgABSK+kcQAAAABJRU5ErkJggg=='), c => c.charCodeAt(0)), 'image/png');
   browser.route('/index', '<title>Home</title><style>body { background-color: #eaf5fb; color: #173552; } #message { color: #d80000; } .hidden { display: none; }</style><body><h1>Hello Magnolia</h1><p id="message">Before script</p><p class="hidden">Hidden example</p><img alt="Red sample image" src="/red.png" width="48" height="48"><p>Read the <a href="/next">next page</a>.</p><script>document.querySelector("#message").textContent = "DOM script updated this text";</script></body>');
   browser.route('/next', '<title>Next</title><h1>Page two</h1><a href="/index">Home</a><p><a href="/long">Long page</a></p><p><a href="/language">Magnolia language example</a></p>');
   browser.route('/language', `<title>Language example</title><p id="greeting">Before</p><a href="/index">Home</a><p><a href="/voxel">Voxel adapter example</a></p><script type="text/x-magnolia">name := 'Magnolia'
document.querySelector('#greeting').textContent <- 'Hello from ' + name</script>`);
   browser.route('/voxel', `<title>Voxel example</title><p id="greeting">Voxel adapter not enabled</p><a href="/language">Back</a><script type="text/x-voxel">var who = "Voxel"; document.querySelector("#greeting").textContent = "Hello from " + who;</script>`);
   browser.route('/long', '<title>Long page</title><h1>Scrolling example</h1>' + Array.from({length: 30}, (_, i) => `<p>Line ${i + 1}</p>`).join('') + '<img src="/red.png" width="48" height="48">');
  }
  function newBrowser(useSimulation) {
   simulated = useSimulation;
   browser = simulated ? browserApi.createSimulation() : browserApi.createNetwork();
   browser.onChange(requestDraw);
   if (simulated) installFixtures();
  }
  function run(promise) {
   if (simulated) {
    for (let i = 0; i < 20; i++) {
     const result = browser.pump();
     if (result.type !== 'ok' || result.delivered === 0) break;
    }
   }
   const owner = browser;
   promise.then(result => {
    if (browser !== owner) return;
    draw();
    if (result.type === 'error') state.textContent += '\n' + JSON.stringify(result);
   });
  }
  newBrowser(true);
  function point(event) {
   const bounds = canvas.getBoundingClientRect();
   return {x: (event.clientX - bounds.left - canvas.clientLeft) * canvas.width / canvas.clientWidth,
           y: (event.clientY - bounds.top - canvas.clientTop) * canvas.height / canvas.clientHeight};
  }
  function inside(p, r) { return r && p.x >= r.x && p.x < r.x + r.width && p.y >= r.y && p.y < r.y + r.height; }
  function scrollTo(value) {
   if (!scrolling) return;
   browser.scrollTo(Math.max(0, Math.min(scrolling.max, Math.round(value))));
   draw();
  }
  canvas.addEventListener('wheel', event => {
   if (scrolling && scrolling.max > 0) { event.preventDefault(); scrollTo(scrolling.offset + event.deltaY * (event.deltaMode === 1 ? 18 : event.deltaMode === 2 ? scrolling.viewport : 1)); }
  }, {passive:false});
  canvas.addEventListener('keydown', event => {
   if (!scrolling || !scrolling.max) return;
   const delta = {ArrowDown:36, ArrowUp:-36, PageDown:scrolling.viewport, PageUp:-scrolling.viewport, Home:-scrolling.max, End:scrolling.max}[event.key];
   if (delta !== undefined) { event.preventDefault(); scrollTo(scrolling.offset + delta); }
  });
  canvas.addEventListener('pointerdown', event => {
   const p = point(event), bar = scrolling && scrolling.scrollbar;
   if (!inside(p, bar)) return;
   event.preventDefault(); canvas.setPointerCapture(event.pointerId);
   const travel = bar.height - bar.thumbHeight;
   if (p.y < bar.thumbY || p.y >= bar.thumbY + bar.thumbHeight) {
    if (travel > 0) scrollTo((p.y - bar.y - bar.thumbHeight / 2) * scrolling.max / travel);
   }
   drag = {y:p.y, offset:scrolling.offset, travel, max:scrolling.max};
  });
  canvas.addEventListener('pointermove', event => {
   if (drag && drag.travel > 0) scrollTo(drag.offset + (point(event).y - drag.y) * drag.max / drag.travel);
  });
  function stopDrag() { drag = null; }
  canvas.addEventListener('pointerup', stopDrag);
  canvas.addEventListener('pointercancel', stopDrag);
  canvas.addEventListener('click', event => {
   if (!canvas.clientWidth || !canvas.clientHeight) return;
   const p = point(event);
   if (scrolling && inside(p, scrolling.scrollbar)) return;
   const control = controls.find(r => inside(p, r));
   if (control) { if (control.action === 'back') run(browser.back()); else if (control.action === 'forward') run(browser.forward()); return; }
   const region = linkRegions.find(r => inside(p, r));
   if (region) run(browser.openLink(region.index));
  });
  document.querySelector('#go').onclick = () => run(browser.navigate(address.value));
  document.querySelector('#back').onclick = () => run(browser.back());
  document.querySelector('#forward').onclick = () => run(browser.forward());
  document.querySelector('#open').onclick = () => run(browser.openLink(Number(document.querySelector('#link').value)));
  document.querySelector('#simulation').onclick = () => { browser.close(); newBrowser(true); address.value = '/index'; run(browser.navigate('/index')); };
  document.querySelector('#network').onclick = () => { browser.close(); newBrowser(false); address.value = 'https://example.com/'; draw(); };
  run(browser.navigate('/index'));
 } catch (error) {
  const notice = document.querySelector('#startup-error');
  notice.textContent = 'Magnolia browser module could not load. Run `python3 tools/browser-demo.py` from the repository root, then open the preview. Deploy browser-web-lib.mjs beside this page and allow CORS for module files if the embedding frame has an opaque origin.';
  notice.hidden = false;
  document.querySelectorAll('button').forEach(button => { button.disabled = true; });
  console.error('Browser demo startup failed:', error);
 }
}
export const ready = initialize();
