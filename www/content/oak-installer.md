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
It creates new files only, does not modify PATH or the registry, and does not
install system GUI or audio dependencies. Windows GUI use and macOS execution
still need testing on those systems; the packages are unsigned.

See the [installer guide](https://github.com/SpcFORK/magnolia/blob/main/docs/oak-installer.md)
for usage, packaging instructions, supported targets, and limitations.
