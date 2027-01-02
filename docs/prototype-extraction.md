# Java prototype extraction and shared media building blocks

Selected portable pieces from the Java/applet prototype now have names based
on their actual purpose rather than the application that first used them:

* `image-jpeg-coeff`, `image-jpeg-idct` and `image-jpeg` decode bounded
  baseline grayscale/JFIF JPEG to straight ARGB. `image-decode.decode` selects
  JPEG or PNG by signature; `image.decode` exposes the same entry point.
  The browser and the opt-in MIDlet resource preflight use it. Limits are
  1 MiB JPEG input, 512 pixels per side and 65,536 pixels. JPEG supports one
  interleaved baseline scan, 8-bit precision, one or three components and
  sampling factors 1 or 2. Progressive, restart, CMYK/Adobe and other JPEG
  profiles are rejected. IDCT and color conversion include modified IJG/
  libjpeg-turbo-derived work; see `third_party/ijg/README.ijg` and
  `third_party/ijg/LICENSE.md`.
* `audio-aiff-stream.probeMono8k` incrementally probes a narrow mono 8 kHz
  signed PCM8/PCM16BE AIFF profile. `audio-aiff.probeMono8k` exposes the same
  operation alongside its existing full-file encoder/decoder. It returns
  `:need`, `:error`, or `{type: :ok, skip, bytes, width}`; success describes
  the payload without requiring the payload itself to be buffered. This is
  not a general streaming AIFF decoder or a Java Sound implementation.
* `compression-deflate.inflate` and `checksum-crc32.crc32` are shared binary
  primitives, used directly by PNG and the compressed SWF reader. Existing
  `applet-zip.inflate` and `applet-zip.crc32` remain compatible forwarding
  entry points. Raw DEFLATE requires an expected output size and explicit
  limit; input and limits cannot exceed 64 MiB. CRC-32 is a checksum, not a
  cryptographic integrity mechanism.
* `jvm-assembler` emits a limited selection of JVM instruction bytes and
  resolves labels, with signed branch checks, duplicate/invalid label checks,
  validated operand widths and a 65,535-byte method limit. The resulting
  bytes must still pass the existing `applet-bytecode` preflight, JVM frame
  requirements and class-file validation. This is not a complete assembler,
  verifier, class-file writer or Java compiler.

`midlet._prepareImages` admits only caller-selected simple names from the same
local JAR as the selected classes. It now uses `applet-zip.selectResource` to
check the bounded archive entry, local/central consistency and CRC before
calling the shared decoder. Both PNG and the JPEG subset are available as an
explicit host extension, not a claim of standard MIDP JPEG support. Resources
are prepared before guest execution and are subject to the existing 512x256,
65,536-pixel per image and 100,000-pixel cumulative limits. The public
`applet-api.prepareImage(bytes)` similarly returns an independently decoded
resource record for an explicitly supplied `midpImages` option; it performs no
implicit file or network access. This does not implement arbitrary Java image
loading, AWT, or MIDlet execution.

The portable fixtures `browser_jpeg`, `jvm_image_resource`, `jvm_assembler`,
`shared_deflate` and `aiff_stream` exercise these interfaces. The JPEG fixture
compares against an ImageMagick decode, and the Chromium integration compares
canvas pixels against Chromium's JPEG decoder. `jvm_image_resource` feeds a
selected local JAR resource into a synthetic class compiled through the bounded
Magnolia JVM verifier and image bridge; it is not a reference-JDK or real-device
test. These focused checks do not establish full browser or Java compatibility.
