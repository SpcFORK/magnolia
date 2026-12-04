# G.711 mu-law decoding

`audio-ulaw` converts G.711 mu-law to signed 16-bit PCM. It is stateless: concatenating the results of successive input chunks gives the same bytes as converting them together. It does not read streams, sniff formats, play audio, schedule playback, or provide a clock.

```oak
audio := import('audio')
sample := audio.ulawSample(0)       // -32124
pcmBytes := audio.ulawPCM16LE(raw)  // raw mu-law byte string -> PCM16 little endian
```

`audio.ulawSample` accepts an integer from 0 to 255 and returns a signed integer, or `?` for invalid input. `audio.ulawPCM16LE` accepts a byte string of up to 65,536 bytes and returns exactly two PCM bytes for each input byte. Invalid or oversized input returns `?`; empty input returns an empty byte string. Both mu-law zero codes decode to zero. These functions are also exposed as `sample` and `pcm16le` by `import('audio-ulaw')`.

`audio.parseAu` now supports AU encoding 1 (mu-law), as well as existing linear PCM encodings. Its output samples are normalized PCM floats; `bitDepth` for mu-law indicates the **encoded** 8-bit sample, not the 16-bit expanded representation. The AU writer remains linear PCM only.

[Java Sound differential results](../reports/audio-ulaw-jdk8-media.json) include every possible mu-law octet and 12,000 transformed samples derived from the uploaded SWF's MP3, checked in raw, irregularly chunked, and AU forms against JDK 8, Magnolia native, and Node. The input was test-resampled and re-encoded, not played as the original SWF.
