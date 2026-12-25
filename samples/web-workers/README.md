# One bundle, every browser context

`contexts.oak` is a single Magnolia program that runs, unchanged, in:

| context | what it does there |
|---|---|
| page (`:browser`) | drives everything below |
| dedicated workers (`:worker`) | a `worker.pool` computing `fib`, then counting into one `worker.sharedBuf` with atomics and a Web Lock |
| shared worker (`:sharedWorker`) | two pages share one hit counter |
| service worker (`:serviceWorker`) | answers tasks and serves `/mg-hello` from its fetch handler |
| audio worklet (`:audioWorklet`) | a gain processor rendered offline |
| paint worklet (`:paintWorklet`) | paints the `#p` element red |
| animation worklet | not shipped by Chrome: degrades to an error result |

```sh
magnolia build --entry contexts.oak --output contexts.js --web
npm i puppeteer-core @sparticuz/chromium      # or CHROME=/path/to/chrome
node harness.mjs
```

Expected output:

```
main [:browser, :browser, true, true, true]
fib [55, 6765, 75025]
where [:worker, :browser, 'worker-0', {role: :pool}]
memory [400, 400]
shared [:sharedWorker, 'hub']
shared hits [1, 2]
sw serviceWorker
audio 0.125
paint ok
animation error
done
paint worklet pixel [255,0,0,255]
service worker fetch: hello from serviceWorker
```

`harness.mjs` serves the page with `Cross-Origin-Opener-Policy: same-origin`
and `Cross-Origin-Embedder-Policy: require-corp`, which shared memory needs.
Without them `info().sharedMemory` is `false`, `sharedBuf` returns an error
result, and the memory step prints `memory error` instead.

The bundle must be loaded as a classic `<script src>` (so it knows its own
URL for spawning) and served over http(s): workers, worklets and service
workers cannot start from `file://`.
