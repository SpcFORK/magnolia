# Audio WAV Helpers (audio-wav)

## Overview

`audio-wav` provides WAV file encoding helpers used internally by `libaudio`. It converts normalised floating-point sample lists to standard PCM WAV binary data at configurable sample rates, channel counts, and bit depths.

This module is typically used through `libaudio`'s `wav` function but can be imported directly for low-level WAV generation.

## Import

```oak
wavLib := import('audio-wav')
// or destructure
{ wav: wav } := import('audio-wav')
```

## Functions

### `wav(samples, sampleRate?, channels?, bitDepth?)`

Encodes a list of normalised floating-point samples (`[-1, 1]`) as a binary WAV file and returns the full file string. All optional parameters have sensible defaults.

| Parameter    | Default | Notes                          |
|--------------|---------|--------------------------------|
| `sampleRate` | 44100   | Hz                             |
| `channels`   | 1       | Mono. Pass 2 for stereo.       |
| `bitDepth`   | 16      | Supported: 8, 16, 32          |

```oak
samples := [0.0, 0.5, 1.0, 0.5, 0.0, -0.5, -1.0, -0.5]
data := wav(samples, 44100, 1, 16)
writeFile('out.wav', data)
```

For stereo, interleave left and right samples: `[L0, R0, L1, R1, ...]`.

```oak
stereoSamples := [0.5, -0.5, 0.8, -0.8]
data := wav(stereoSamples, 44100, 2, 16)
```

## Format Details

The output conforms to standard PCM WAV (format tag 1, little-endian). The file begins with the 44-byte RIFF/WAVE header followed by the data chunk. Samples are clipped to [-1, 1] before encoding.

| Bit depth | Encoding        |
|-----------|-----------------|
| 8         | Unsigned byte   |
| 16        | Signed 16-bit   |
| 32        | Signed 32-bit   |
## Parallel Batch Operations

### `pbatchWav(specs)`

Encodes multiple sample lists into WAV byte strings in parallel. Each spec is `{ samples, sampleRate?, channels?, bitDepth? }`.

```oak
pbatchWav([{ samples: s1 }, { samples: s2, bitDepth: 32 }])
```

### `pbatchParseWav(dataList)`

Decodes multiple WAV byte strings in parallel.

```oak
pbatchParseWav([wavData1, wavData2])
// => [{ sampleRate, channels, bitDepth, samples }, ...]
```
## Bit-exact IEEE float WAV

`audio-wav` and `audio` also expose an opt-in path for little-endian
`WAVE_FORMAT_IEEE_FLOAT` (format tag 3):

```oak
f := import('ieee754')
a := import('audio')
written := a.wavFloatBits([f.f32(2147483648), f.f32(2139095041)], 48000, 1, 32)
read := a.parseWavFloatBits(written.value)
// read.samples retains negative zero and the signaling NaN payload as bits.
```

`wavFloatBits(samples, sampleRate, channels, bitDepth)` returns
`{type: :ok, value: binaryString}` or `{type: :error, code}`. Samples must be
shared `ieee754.f32` or `ieee754.f64` values matching the requested depth,
interleaved by channel; incomplete frames are rejected. It emits a `fmt `
chunk with extension size zero, a `fact` frame count and a `data` chunk.
`parseWavFloatBits(data)` returns `{type: :ok, sampleRate, channels,
bitDepth, samples}` or a structured error. Unknown RIFF chunks are skipped
with word padding; chunk extents, one `fmt ` and one `data` chunk, format,
byte rate, block alignment and complete frames are checked. The `fact` chunk
is not used to validate frame count. The entire RIFF must match its declared
size. Both paths allow 1–32 channels, sample rates 1–384000 Hz, 32/64-bit
samples, and up to 65,536 interleaved samples. The parser additionally caps
input at 8 MiB and 4,096 chunks. WAVE_FORMAT_EXTENSIBLE, RF64, compressed
WAV and multiple data chunks are not supported.

This path preserves bits, including signed zero, infinities and NaN payloads;
it does not convert to host numeric samples or perform audio processing. The
existing integer PCM `wav` and `parseWav` APIs are unchanged. NIO buffers can
hold these same tagged values, but WAV framing does not require mutable NIO
position, mark or byte-order state.

For bounded integer PCM parsing and a writer that pads odd-length data chunks,
use `audio.parseWavChecked` and `audio.wavPcmChecked`; see
[checked PCM audio](audio-pcm-checked.md). The legacy PCM APIs remain unchanged.
