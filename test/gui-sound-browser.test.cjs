// Browser adapter lifecycle and rejected-play races without a sound device.
const test = require('node:test');
const assert = require('node:assert/strict');
require('../lib/gui-sound-browser.js');
const atom = name => Symbol.for(name);
const op = (backend, name, value) => backend.command(atom(name), value);

class FakeAudio {
  constructor() { this.callbacks = new Map(); this.currentTime = 0; this.duration = 2; this.paused = true; FakeAudio.instances.push(this); }
  addEventListener(name, cb) { this.callbacks.set(name, cb); }
  removeEventListener(name, cb) { if (this.callbacks.get(name) === cb) this.callbacks.delete(name); }
  dispatch(name) { this.callbacks.get(name)?.(); }
  pause() { this.paused = true; }
  removeAttribute() { this.src = ''; }
  load() {}
  play() { this.paused = false; return new Promise((resolve, reject) => { this.resolve = resolve; this.reject = reject; }); }
}
FakeAudio.instances = [];

test('reports no browser audio support', () => {
  delete globalThis.Audio;
  assert.equal(MagnoliaSound.createBrowserBackend().type, atom('error'));
});

test('honors media events, rejected play, stale promises and cleanup', async () => {
  globalThis.Audio = FakeAudio;
  const backend = MagnoliaSound.createBrowserBackend();
  const events = [];
  assert.equal(backend.listen(e => events.push(e)).type, atom('ok'));
  assert.equal(backend.listen(() => {}).type, atom('error'));
  assert.equal(op(backend, 'volume', 0.25).type, atom('ok'));
  assert.equal(op(backend, 'mute', true).type, atom('ok'));
  assert.equal(op(backend, 'load', 'música.wav').type, atom('error'));
  assert.equal(op(backend, 'load', 'first.wav').type, atom('ok'));
  const first = FakeAudio.instances.at(-1);
  assert.equal(first.volume, 0.25);
  assert.equal(first.muted, true);
  first.dispatch('loadedmetadata');
  assert.equal(events.at(-1).type, atom('ready'));
  op(backend, 'play');
  first.reject(new Error('play blocked'));
  await Promise.resolve();
  assert.equal(events.at(-1).type, atom('error'));
  assert.match(events.at(-1).error, /play blocked/);
  op(backend, 'play');
  op(backend, 'pause');
  const count = events.length;
  first.reject(new Error('stale rejection'));
  await Promise.resolve();
  assert.equal(events.length, count);
  assert.equal(events.at(-1).type, atom('paused'));
  op(backend, 'load', 'second.wav');
  first.dispatch('ended');
  assert.equal(events.length, count);
  const second = FakeAudio.instances.at(-1);
  op(backend, 'play');
  second.dispatch('playing');
  assert.equal(events.at(-1).type, atom('playing'));
  second.dispatch('ended');
  assert.equal(events.at(-1).type, atom('ended'));
  second.currentTime = 1;
  op(backend, 'stop');
  assert.equal(second.currentTime, 0);
  assert.equal(events.at(-1).type, atom('stopped'));
  assert.equal(op(backend, 'volume', 2).type, atom('error'));
  assert.equal(op(backend, 'close').type, atom('ok'));
  second.dispatch('ended');
  assert.equal(events.at(-1).type, atom('stopped'));
  assert.equal(op(backend, 'play').type, atom('error'));
  delete globalThis.Audio;
});
