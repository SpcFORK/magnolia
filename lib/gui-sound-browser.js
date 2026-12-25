// Browser adapter for gui-sound.oak. Load this script in the owning page.
// One backend owns one HTMLAudioElement; it never changes system volume.
(function (root) {
  'use strict';
  const atom = name => Symbol.for(name);
  const ok = () => ({ type: atom('ok') });
  const fail = error => ({ type: atom('error'), error: String(error && error.message || error) });

  function create() {
    if (typeof root.Audio !== 'function') return fail('HTML audio is unavailable in this context');
    let listener = null;
    let audio = null;
    let handlers = [];
    let closed = false;
    let epoch = 0;
    let intent = 'idle';
    let volume = 1;
    let muted = false;

    function emit(type, extra = {}) {
      if (!closed && listener) listener({ type: atom(type), ...extra });
    }
    function timing(element) {
      return {
        position: Number.isFinite(element.currentTime) ? element.currentTime : 0,
        duration: Number.isFinite(element.duration) ? element.duration : null,
      };
    }
    function dispose() {
      if (!audio) return;
      for (const [name, callback] of handlers) audio.removeEventListener(name, callback);
      handlers = [];
      audio.pause();
      audio.removeAttribute('src');
      audio.load();
      audio = null;
    }
    function attach(element) {
      const on = (name, callback) => {
        element.addEventListener(name, callback);
        handlers.push([name, callback]);
      };
      on('loadedmetadata', () => {
        if (audio === element && intent === 'loading') {
          intent = 'ready';
          emit('ready', timing(element));
        }
      });
      on('playing', () => {
        if (audio === element && intent === 'playing' && !element.paused) emit('playing', timing(element));
      });
      on('timeupdate', () => { if (audio === element) emit('time', timing(element)); });
      on('seeked', () => { if (audio === element) emit('time', timing(element)); });
      on('ended', () => {
        if (audio === element && intent === 'playing') {
          intent = 'ended';
          emit('ended', timing(element));
        }
      });
      on('error', () => {
        if (audio === element) emit('error', { error: `media error ${element.error ? element.error.code : 'unknown'}` });
      });
    }

    return {
      listen(callback) {
        if (closed || listener || typeof callback !== 'function') return fail('sound listener unavailable');
        listener = callback;
        return ok();
      },
      command(operation, value) {
        if (closed) return fail('sound backend is closed');
        const op = typeof operation === 'symbol' ? Symbol.keyFor(operation) : '';
        try {
          switch (op) {
            case 'load': {
              if (value == null || String(value).length === 0) return fail('sound source is empty');
              // Oak strings are byte strings; require non-ASCII URL text to
              // be percent-encoded rather than silently misinterpreting it.
              if (/[^\x00-\x7f]/.test(String(value))) return fail('sound URL must be ASCII or percent-encoded');
              epoch++;
              dispose();
              const element = new root.Audio();
              audio = element;
              intent = 'loading';
              element.preload = 'auto';
              element.volume = volume;
              element.muted = muted;
              attach(element);
              element.src = String(value);
              element.load();
              return ok();
            }
            case 'play': {
              if (!audio) return fail('load a sound first');
              const element = audio;
              const request = ++epoch;
              const previousIntent = intent;
              intent = 'playing';
              let pending;
              try {
                pending = element.play();
              } catch (error) {
                epoch++;
                intent = previousIntent;
                throw error;
              }
              if (pending && typeof pending.catch === 'function') {
                pending.catch(error => {
                  if (!closed && audio === element && request === epoch) {
                    intent = 'error';
                    emit('error', { error: String(error && error.message || error) });
                  }
                });
              }
              return ok();
            }
            case 'pause':
              if (!audio) return fail('load a sound first');
              epoch++;
              intent = 'paused';
              audio.pause();
              emit('paused', timing(audio));
              return ok();
            case 'stop':
              if (!audio) return fail('load a sound first');
              epoch++;
              intent = 'stopped';
              audio.pause();
              audio.currentTime = 0;
              emit('stopped', timing(audio));
              return ok();
            case 'seek':
              if (!audio) return fail('load a sound first');
              if (!Number.isFinite(value) || value < 0) return fail('invalid seek position');
              audio.currentTime = value;
              return ok();
            case 'volume':
              if (!Number.isFinite(value) || value < 0 || value > 1) return fail('invalid volume');
              if (audio) audio.volume = value;
              volume = value;
              return ok();
            case 'mute':
              if (typeof value !== 'boolean') return fail('invalid mute value');
              if (audio) audio.muted = value;
              muted = value;
              return ok();
            case 'close':
              epoch++;
              dispose();
              closed = true;
              listener = null;
              return ok();
            default:
              return fail('unsupported sound command');
          }
        } catch (error) {
          return fail(error);
        }
      },
    };
  }
  root.MagnoliaSound = Object.freeze({ createBrowserBackend: create });
})(globalThis);
