# GUI sound controls

`GUI.soundControl(backend)` provides app-level playback controls with one
backend-owned player. The same Oak API can be used on Windows, Linux or the
web **when a playback backend for that host is supplied**. The Oak controller
does not itself produce audio, and this repository does not currently include
a playback backend for this controller on Windows, Linux or the web. Missing
or rejected backends return errors rather than reporting simulated playback.

## Player API

```oak
gui := import('GUI')
// backend is provided by the host (see below).
player := gui.soundControl(backend)
if player.type != :error -> {
    player.onChange(fn(state) print(string(state.status) + '\n'))
    player.setVolume(0.4)  // per player, not the system master volume
    player.setMuted(false)
    player.load('sound.wav')  // source format depends on the supplied backend
    player.play()
}
```

- `load(source)` accepts a nonempty string interpreted by the backend. The
  controller does not accept raw Oak sample arrays or buffers.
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

Call the player and deliver backend events on the GUI's owning context.
`onChange` runs synchronously when a change is delivered, including for
commands whose backends emit events synchronously. It is not a thread-safe
queue. A native adapter receiving events on another thread needs an explicit
GUI-thread handoff. There is no automatic attachment to a window, mixing,
streaming samples, device selection, or OS media-key integration here.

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
