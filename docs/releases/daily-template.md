## Magnolia {{RELEASE_TAG}}

Source commit: `{{SOURCE_COMMIT}}`. Release workflow commit: `{{HELPER_COMMIT}}`.

Seven runtime binaries cover Linux x64/arm64, Windows x64/arm64, macOS x64/arm64 and OpenBSD x64. Offline and HTTPS-download installers are provided for Linux and macOS x64/arm64 and Windows x64. Web installers verify the pinned runtime length and SHA-256. `SHA256SUMS.txt` covers every other asset.

On Windows, the offline GUI requests Vulkan then OpenGL or a fallback presenter, but the shader is CPU-rendered and real GPU and multi-monitor DPI behavior have not been independently verified. The Windows download window uses GDI; Linux and macOS installers remain terminal-only. The offline Windows controls lack native screen-reader elements.

Binaries are unsigned and unnotarized; checksums alone do not authenticate the publisher. Cross-compilation does not prove target-OS GUI or installer behavior. Linux x64 offline and network installers were smoke-tested before promotion.

The release workflow does not wait for all CI checks. Review the checks for the source commit; previous CodeQL and GUI renderer checks have failed. An import-bundling edge case and incomplete test/tool migration remain. The repository includes original Flash class files whose independent provenance and redistribution rights have not been established.
