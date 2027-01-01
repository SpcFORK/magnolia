# Bounded PCM audio interchange

`audio` provides opt-in `parseWavChecked`, `parseAiffChecked`,
`parseAuChecked` and `parseOggChecked`. They return
`{type: :ok, sampleRate, channels, bitDepth, samples}` or
`{type: :error, code}`. They validate framing before decoding; the original
`parseWav`, `parseAiff`, `parseAu` and `parseOgg` are unchanged.

The checked WAV, AIFF and AU readers support 8-, 16- and 32-bit integer PCM,
1–32 channels, integral sample rates from 1 to 384,000 Hz, at most 65,536
interleaved samples and an 8 MiB input. RIFF/WAVE and AIFF require exact
container lengths and one each of their required chunks; unknown chunks are
skipped with the required even-byte padding. WAV checks PCM format, byte
rate, block alignment and complete frames. AIFF accepts normalized positive
80-bit rates in the stated integral range, validates COMM/SSND spans and the
SSND offset, and decodes the declared frame count. AU checks its data range,
including the unknown-size sentinel, and complete frames; bytes after an
explicitly sized AU payload are ignored. Compressed formats, AIFF-C, RF64,
WAVE_FORMAT_EXTENSIBLE and non-integer AIFF rates are outside these profiles.

`wavPcmChecked(samples, rate, channels, depth)`, `aiffPcmChecked(...)` and
`auPcmChecked(...)` validate the same output bounds, numeric samples and
complete interleaved frames, returning `{type: :ok, value: bytes}` or a
structured error. They use the legacy PCM sample conversion and clipping but
add RIFF/AIFF padding for odd-byte payloads. The legacy WAV and AIFF writers
remain byte-for-byte unchanged; their odd-length 8-bit payloads omit this pad,
so use the checked writers when producing such files.

```oak
a := import('audio')
encoded := a.aiffPcmChecked([0.0, 0.5, -0.5], 8000, 1, 8)
result := a.parseAiffChecked(encoded.value)
```

`parseOggChecked` covers only Magnolia's custom signed PCM16-in-Ogg profile,
not Vorbis, Opus or arbitrary Ogg streams. It verifies page CRCs, serial and
sequence continuity, BOS/EOS, the single-packet lacing used by this profile,
granule sample counts, complete frames and no trailing bytes, before calling
the existing decoder. It accepts at most 4,096 pages and the same 8 MiB / 65,536
sample / rate / channel bounds. CRC detects accidental corruption, not
authenticity.

`chunk-spans.header(data, position, limit, :little|:big)` is the reusable
RIFF/IFF framing primitive. It checks an eight-byte chunk header, declared
payload end and padded end against the enclosing limit. It returns `:need`
when the header has not arrived yet; a successful descriptor can describe a
payload not yet buffered. It does not interpret tags, padding bytes or format
policy. The streaming AIFF probe and IEEE float WAV reader reuse it with their
own limits and diagnostics.

For headerless PCM, `rawEncodeChecked(samples, channels, depth, signed?,
order)` and `rawDecodeChecked(data, channels, depth, signed?, order)` use the
same sample and channel limits and reject incomplete frames. `order` is `:le`
or `:be`. Both signed and unsigned PCM8 are supported; 16- and 32-bit PCM
must be signed. All parameters are required, as the stream has no header.
The checked decoder returns `{type: :ok, channels, bitDepth, samples}` and
no sample rate. Existing `rawEncode` and `rawDecode` remain unchanged.
