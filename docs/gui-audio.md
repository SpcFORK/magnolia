# GUI sound controls

`GUI.soundPlayer(options)` creates a per-player Oak sound controller. The web
target uses a browser audio element directly from Oak; no separate JavaScript
adapter is needed. Native 64-bit Windows and Linux targets use SDL2 queued
audio, which must be installed separately. Linux uses `libSDL2-2.0.so.0`;
Windows uses `SDL2.dll`. The Linux implementation has been exercised with SDL's
dummy driver, not a physical device; Windows playback remains unverified.
`GUI.soundControl(backend)` remains available for application-provided backends.
Neither API changes system volume.

## Player API

```oak
gui := import('GUI')
player := gui.soundPlayer(?)
if player.type != :error -> {
    player.onChange(fn(state) print(string(state.status) + '\n'))
    player.setVolume(0.4)  // per player, not the system master volume
    player.setMuted(false)
    player.load('sound.wav')
    player.play()
    // In a GUI application, attach once and let GUI.poll drive playback.
    // gui.attachSoundPlayer(window, player)
    // Otherwise call player.poll() regularly on this same thread.
    // Call player.close() when finished.
}
```

- `load(source)` accepts a local WAV path for the native player. The supported
  format is uncompressed signed 16-bit little-endian PCM, mono or stereo,
  8–48 kHz, with a maximum file size of 32 MiB. The RIFF file must have one
  `fmt ` chunk and one nonempty `data` chunk, complete frames, and at most
  4,096 chunks; unknown chunks and their word-alignment padding are supported.
  Compressed audio, URLs and direct sample buffers are not supported. Custom
  backends interpret sources themselves. On the web, the source is a media URL (ASCII or percent-encoded,
  including caller-owned `blob:` URLs); format and codec support depend on the
  browser. The caller is responsible for revoking its own blob URLs.
- `play()`, `pause()`, `stop()` and `seek(seconds)` submit commands.
  `seek` accepts finite nonnegative seconds; media may reject a seek.
- `setVolume(level)` accepts a number in `[0, 1]`. `setMuted(bool)` is
  independent and preserves the chosen volume. These affect only this
  player, not the OS, another application or other players.
- `state()` returns a fresh snapshot with `status`, `source`, `volume`,
  `muted`, `position`, `duration`, `error` and `closed`. `duration` may be
  unknown (`?`). `onChange(fn(snapshot))` subscribes to later changes; it
  does not emit an initial snapshot. Call `close()` when done; closing is
  idempotent and ignores late events.
- Commands return `{type: :ok}` when accepted or `{type: :error, error: ...}`.
  Acceptance does not mean playback started: status becomes `:playing` only
  after the backend confirms it. Backends should report asynchronous decode
  and device failures as `:error` state changes. Source loading
  reports `:loading` until the backend reports readiness. Position reflects
  backend events, not a local clock.

### Web playback

Compile the Oak program with `magnolia build --web` and serve the resulting
bundle from a browser page. [`samples/gui-web-sound.oak`](../samples/gui-web-sound.oak)
creates a small URL player entirely in Oak. The host page needs a body and a
script tag loading the bundle; serve a compatible audio file or enter a URL.
Call `play()` from a user gesture when required by browser autoplay policy.
Loading and playback are asynchronous: `:playing` requires a browser event,
and denied play promises and media errors produce `:error` snapshots. Browser
codec, CORS, network and autoplay restrictions apply. Browser events update
state without polling; `player.poll()` is a no-op on web, so attaching it to a
GUI window is optional. Playback volume and mute affect this player only.

The Oak-only lifecycle fixture can be run without a browser or audio device:

```sh
./magnolia build --web --entry test/gui-sound-web-fake.oak --output build/gui-sound-web-fake.js
node build/gui-sound-web-fake.js
```


### Native playback

The native player must be polled often enough to keep its bounded audio queue
filled. `GUI.attachSoundPlayer(window, player)` calls `player.poll()` once per
`GUI.poll(window)`; `GUI.detachSoundPlayer(window, id)` removes it. Attaching
and detaching do not transfer ownership: close the player yourself, including
when the window closes. A closed player is detached on the next poll. The
player may instead be polled explicitly from the owning GUI thread. If polling
stops, queued audio drains and playback can underrun. Sample scaling runs on
the GUI thread and can also cause underruns under load; real-time performance
is not guaranteed. Time and completion are estimated from SDL's queue, not the hardware output clock; already-buffered
hardware audio can lag pause, seek, volume or mute changes.

On native hosts, volume and mute are applied to this player's PCM in Oak,
without changing the OS mixer. No resampling, device selection or general
media decoding is provided by this layer. SDL may use its own native device and driver facilities. Loading
is synchronous and the whole WAV is held in memory. For the example GUI see
[`samples/gui-sound-player.oak`](../samples/gui-sound-player.oak).

Call the player and deliver backend events on the GUI's owning context.
`onChange` runs synchronously when a change is delivered, including for
commands whose backends emit events synchronously. It is not a thread-safe
queue. A native adapter receiving events on another thread needs an explicit
GUI-thread handoff. There is no raw-sample streaming, application mixing,
OS media-key integration, or automatic player cleanup on window close.

## Native setup and verification

Use the native Oak runtime with SDL2 available to the system loader. On Linux
this requires the cgo-enabled Magnolia build; on Windows use a trusted matching
64-bit `SDL2.dll`. `gui.soundPlayer({library: path})` can select an explicit,
trusted library path. A missing SDL library or audio device returns an error.
This does not bundle SDL2 or implement device drivers in Oak. The standalone
packaged runtime still requires the external library; the experimental native
compiler and generated Go target have not been verified with this player.

The Oak integration fixture `test/gui-sound-sdl.integration.oak` takes a
one-second, 16 kHz, mono PCM16 WAV path. With `SDL_AUDIODRIVER=dummy`, it checks
real SDL queue behavior without audible output or a physical device.

## Host backend contract

An injected backend is an object with:

- Start with per-player volume `1` and mute `false`, matching the controller's
  initial snapshot.
- `listen(callback)` — register one event callback and return `{type: :ok}`
  or an error object. The backend must not retain it if registration fails.
- `command(op, value)` — accept `:load`, `:play`, `:pause`, `:stop`, `:seek`,
  `:volume`, `:mute` and `:close`. Return `{type: :ok}` or an error object.
  Errors should not emit success events. Close must release resources and
  suppress future callbacks. Backends should suppress stale events from
  replaced sources and cancelled operations.
- Events have `type` of `:ready`, `:playing`, `:paused`, `:stopped`,
  `:ended`, `:time` or `:error`. Optional finite nonnegative `position` and
  `duration` are in seconds; `:error` carries an error string.

Accepted operations can still fail asynchronously. The controller does not
roll back an external device if a backend partially acts and then errors;
backends should make their synchronous commands atomic where possible.

## Existing spatial and legacy Windows APIs

`gui-audio` also contains viewport-relative pan/gain calculations and
`spatialApplyToSamples` / `spatialMixSources`: these transform sample data,
not play it. `audio.oak` supplies synthesis and file-format helpers.

The existing `getSystemVolume`, `setSystemVolume`, `setAppVolumeName`, and
media-transport helpers use experimental Windows PowerShell/WinRT code. They
are not cross-platform, are not connected to the new player, and have not been
verified as working device/session integrations. In particular,
`setAppVolumeName` does not actually set a session name, and the transport
helper does not wire its advertised callbacks. `setSystemVolume` attempts to
change the **system-wide** setting; do not confuse it with player volume.
