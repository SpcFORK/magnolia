---
title: Installing Magnolia
origin: magnolia
author: SpcFORK
date: 2026-11-26T12:00:00Z
---

[Latest releases](https://github.com/SpcFORK/magnolia/releases/latest) include
runtime binaries and offline and network installers. The offline installer
contains the runtime and license notices; no Go toolchain or network connection
is needed to install it. Network installers download a pinned runtime and check
its length and SHA-256. Checksums detect corruption, but do not authenticate
these unsigned, unnotarized releases.

On Windows x64 the offline installer has an animated graphical interface, a
folder picker, and keyboard-accessible Browse and Install controls. It asks
before replacing existing files and separately asks before updating the user
PATH. The download installer shows a native progress window. Linux and macOS
installers currently use a terminal interface; `--add-to-path` is optional.
No installer adds graphical or audio dependencies for you.

The Windows offline background is computed on the CPU, then presented using
Vulkan, OpenGL, or a fallback where available. The download window uses GDI.
Automated Windows tests exercise rendering and layout, but real GPU hardware,
visual quality, and multi-monitor DPI changes still need independent testing.
The offline GUI controls do not yet expose native screen-reader elements.

See the [installer guide](https://github.com/SpcFORK/magnolia/blob/main/docs/oak-installer.md)
for supported targets, safe replacement and recovery behavior, PATH details,
and current limitations.
