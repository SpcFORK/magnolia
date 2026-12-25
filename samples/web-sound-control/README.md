# Browser sound controls

This demo uses `GUI.soundControl` and the browser adapter in
`lib/gui-sound-browser.js`. It synthesizes a small WAV in the page and exposes
play, pause, stop, seek, volume and mute controls. Click **Play**: browsers may
block playback that does not originate in a user gesture. The tone belongs to
this player only; it does not change the system volume.

From the repository root:

```sh
mkdir -p build
./magnolia build --entry samples/web-sound-control/sound.oak --output build/web-sound-control.js --web
cd samples/web-sound-control
npm install --no-save --no-package-lock --ignore-scripts puppeteer-core @sparticuz/chromium
node harness.mjs
```

The harness serves the sample over loopback, clicks the controls in Chromium,
and checks real `HTMLAudioElement` state transitions. It passes `--mute-audio`
so it does not check audible sound or hardware output. `CHROME` may point to a
local Chromium, and `MG_BUNDLE` may point to another bundle. Minimal Linux
containers may need Chromium's NSS libraries on `LD_LIBRARY_PATH`.

Native Windows and Linux sound output require an injected native backend;
none is included yet. See [the API and backend contract](../../docs/gui-audio.md).
