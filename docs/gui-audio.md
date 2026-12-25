# GUI sound controls

`GUI.soundControl(backend)` provides app-level playback controls with one
backend-owned player. The same Oak API can be used on Windows, Linux or the
web **when a playback backend for that host is supplied**. This repository
includes a browser `HTMLAudioElement` backend; it does **not** yet provide a
native Windows or Linux playback backend for this controller. Missing or
rejected backends return errors rather than reporting simulated playback.

## Player API

```oak
gui := import('GUI')
// backend is provided by the host (see below).
player := gui.soundControl(backend)
if player.type != :error -> {
    player.onChange(fn(state) print(string(state.status) + '\n'))
    player.setVolume(0.4)  // per player, not the system master volume
    player.setMuted(false)
    player.load('https://example.com/sound.wav')
    // On the web, call play from a user gesture if the browser requires it.
    player.play()
}
```

- `load(source)` accepts a nonempty string interpreted by the backend. The
  browser accepts an ASCII or percent-encoded media URL, including caller-owned
  `blob:` URLs. It does not accept raw Oak sample arrays or buffers.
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
  after the backend confirms it. Decode errors, device failures and rejected
  browser play promises arrive as `:error` state changes. Source loading
  reports `:loading` until the backend reports readiness. Position reflects
  backend events, not a local clock.

Call the player and deliver backend events on the GUI's owning context.
`onChange` runs synchronously when a change is delivered, including for
commands whose backends emit events synchronously. It is not a thread-safe
queue. A native adapter receiving events on another thread needs an explicit
GUI-thread handoff. There is no automatic attachment to a window, mixing,
streaming samples, device selection, or OS media-key integration here.

## Browser backend

Serve [`lib/gui-sound-browser.js`](../lib/gui-sound-browser.js) as a page
script **before** the compiled Oak bundle. In the Oak page context:

```oak
backend := globalThis.MagnoliaSound.createBrowserBackend()
player := gui.soundControl(backend)
```

It owns one `HTMLAudioElement`, reports metadata, playback, seek/time,
completion and media errors, and disposes listeners on close. Browser codec
support, cross-origin policy and autoplay rules apply. `play()` may be
accepted and later rejected, for example without a user gesture. Replaced
sources and superseded play-promise rejections do not update the new player
state. The caller owns and must revoke any blob URL it creates.

[`samples/web-sound-control`](../samples/web-sound-control/) includes a
browser-hosted player and an automated Chromium test using a locally generated
WAV. The test verifies real HTML media state transitions with browser audio
output muted; it does not verify audible output or a physical sound device.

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
