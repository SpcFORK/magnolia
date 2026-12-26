---
title: Oak-based Magnolia installer
date: 2026-11-26T12:00:00Z
---

Magnolia has an experimental installer written in Oak. The Windows x64 package
uses Magnolia's GUI and Windows libraries; the portable Linux and macOS
packages currently use a terminal interface. Each package includes the
interpreter and license notices, so installation requires no Go toolchain or
network connection.

The installer checks the executable format and architecture with `editbinary`
and does not alter the executable. This check is not signature verification.
The currently published daily-16 package creates new files only. On the
unreleased development branch, the Windows GUI asks before replacing existing
Magnolia files; the terminal installer requires `--replace`. Previous regular
files are retained in a backup directory. Recovery is best-effort and is not
safe against concurrent changes; see the guide before installing. Neither
version modifies PATH or the registry or installs system GUI/audio dependencies.
The packages are unsigned; the revised Windows GUI has not been visually
validated on a native desktop, and macOS execution still needs testing.

The development design includes a Magnolia CPU port of the
[BSD-licensed Flurry WebGL implementation](https://github.com/orta/flurry):
star and spark attractors, particle dynamics, a generated smoke atlas and
additive feedback trails. It uses a small upscaled framebuffer and reduced
frame rate; it is not the original macOS screensaver or GPU rendering. Native
performance and visual behavior still need desktop validation.

See the [installer guide](https://github.com/SpcFORK/magnolia/blob/main/docs/oak-installer.md)
for usage, packaging instructions, supported targets, and limitations.
