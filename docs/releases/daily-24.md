## Magnolia daily-24

Source commit: `{{SOURCE_COMMIT}}` (merged PR #10). Release build helper commit: `{{HELPER_COMMIT}}`.

Seven runtime binaries cover Linux x64/arm64, Windows x64/arm64, macOS x64/arm64 and OpenBSD x64. Offline and HTTPS-download installers are provided for Linux and macOS x64/arm64 and Windows x64. Web installers verify the pinned runtime length and SHA-256. `SHA256SUMS.txt` covers every other asset.

Binaries are unsigned and unnotarized; checksums alone do not authenticate the publisher. Cross-compilation does not prove target-OS GUI or installer behavior. Linux x64 offline and network installers were smoke-tested.

Released before CI completed at the requester's direction. CodeQL and GUI renderer checks had failed; an import-bundling edge case and incomplete test/tool migration remain. The repository includes original Flash class files whose independent provenance and redistribution rights have not been established.
