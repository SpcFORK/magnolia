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
The daily-17 experimental prerelease asks before replacing existing Magnolia
files in its Windows GUI; the terminal installer requires `--replace`. Previous
regular files are retained in a backup directory. Recovery is best-effort and
is not safe against concurrent changes; see the guide before installing.
Neither installer modifies PATH or the registry or installs system GUI/audio
dependencies.
The packages are unsigned; the revised Windows GUI has not been visually
validated on a native desktop, and macOS execution still needs testing.

The Windows installer background uses a CPU-rendered particle simulation:
star and spark attractors, particle dynamics, a generated smoke atlas and
additive feedback trails. It uses a small upscaled framebuffer across the
window and a reduced frame rate; it is not the original macOS screensaver or GPU rendering. Native
performance and visual behavior still need desktop validation. The development
branch replaces the daily-17 background with a newly written Magnolia effect;
the published daily-17 assets have not changed.

See the [installer guide](https://github.com/SpcFORK/magnolia/blob/main/docs/oak-installer.md)
for usage, packaging instructions, supported targets, and limitations.
