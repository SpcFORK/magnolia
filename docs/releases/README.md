# Publishing a daily release

The **Publish Magnolia release** workflow can be started on `main` with a new
tag such as `daily-25`:

```sh
gh workflow run release-package.yml --ref main -f tag=daily-25
```

Pushing a `daily-*` tag also starts the workflow when the tagged commit
contains this workflow. The tag must resolve to a commit in main's history;
manual runs must use `main`. Tags must be `daily-` followed by digits. The
workflow refuses to change a completed or unrelated release. Rerunning the
same failed workflow can resume its own marked, incomplete prerelease.

It builds seven runtime binaries, five offline installers, five web installers,
a combined license file, and a checksum manifest. The Linux x64 offline
installer must restore the exact built runtime before upload; the web installer
must download and restore it after upload. Only then is the prerelease promoted
to a normal release. A failure leaves a prerelease marked as in progress, not
an ostensibly complete release. Artifacts are unsigned and cross-compilation
alone does not establish target-platform behavior.

This workflow does not wait for CI or claim it passed. Review the checks for
the source commit separately. Release notes and known limitations come from
`daily-template.md`.
