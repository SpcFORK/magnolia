package main

// selfsnapshot.go — Go-free binary updates. A magnolia binary may carry a
// self-snapshot trailer appended at EOF:
//
//	[exe bytes][vfs msgpack map][24-byte size][8-byte magic "mgsnap\x01\x00\x00\x00"]
//
// The map has the same shape as the pack VFS (path -> source bytes), written
// by tools/selfupdate.oak via libmsgpack. When the trailer is present, every
// stdlib import resolves from the snapshot FIRST (LoadLib), so Oak-level
// changes — lib/*.oak, the compressor, editbinary — ship into the binary
// without any Go toolchain. Engine (.go) changes still require a rebuild;
// tools/rebuild-toolchain.sh is the documented one-time path for that.
//
// The trailer reuses the pack VFS encoding and bounds (decodePackedVFSFiles),
// but a dedicated magic: a snapshot-only trailer must NOT activate the packed
// program runner (runPackFile) — the binary stays a normal CLI.

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"sync"
)

const snapshotMagic = "mgsnap\x01\x00\x00\x00"

var (
	snapshotOnce   sync.Once
	snapshotFiles  map[string][]byte
	snapshotLoaded bool
)

// loadSelfSnapshot reads the running executable's snapshot trailer once per
// process. Missing or malformed trailers leave snapshotFiles nil — the
// binary then behaves exactly like a plain build.
func loadSelfSnapshot() {
	snapshotOnce.Do(func() {
		snapshotLoaded = true
		exePath, err := os.Executable()
		if err != nil {
			return
		}
		f, err := os.Open(exePath)
		if err != nil {
			return
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return
		}
		size := info.Size()
		// trailer tail = 24-byte size field + 10-byte magic ('mgsnap' + 4
		// escape bytes) = 34 bytes. len("mgsnap\x01\x00\x00\x00") is 10, not 8 —
		// an 8-byte window made bytes.Equal always false and silently
		// disabled the entire snapshot mechanism.
		const tailLen = int64(len(snapshotMagic)) + 24 // 34
		if size < tailLen+24 {
			return
		}
		tail := make([]byte, tailLen)
		if _, err := f.ReadAt(tail, size-tailLen); err != nil {
			return
		}
		if !bytes.Equal(tail[24:], []byte(snapshotMagic)) {
			return
		}
		vfsLen, err := strconv.ParseInt(string(bytes.TrimLeft(tail[:24], " ")), 10, 64)
		if err != nil || vfsLen < 1 || vfsLen > maxPackedVFSBytes || vfsLen > size-tailLen-24 {
			fmt.Printf("selfsnapshot: invalid trailer length, ignoring\n")
			return
		}
		data := make([]byte, int(vfsLen))
		if _, err := f.ReadAt(data, size-tailLen-vfsLen); err != nil {
			return
		}
		files, err := decodePackedVFSFiles(data)
		if err != nil {
			fmt.Printf("selfsnapshot: undecodable trailer, ignoring: %s\n", err)
			return
		}
		snapshotFiles = files
	})
}

// snapshotCmdSource returns updated CLI command source for name, if the
// snapshot carries 'cmd/<name>.oak'. Same precedence as libs: the trailer
// overrides the go:embed'd command set.
func snapshotCmdSource(name string) ([]byte, bool) {
	loadSelfSnapshot()
	if snapshotFiles == nil {
		return nil, false
	}
	if data, ok := snapshotFiles["cmd/" + name + ".oak"]; ok && len(data) > 0 {
		return data, true
	}
	return nil, false
}

// snapshotLibSource returns updated stdlib source for name, if the snapshot
// carries it. Keys are tried in the shapes a lib import can take:
// 'lib/<name>.oak' (canonical) and '<name>.oak'.
func snapshotLibSource(name string) ([]byte, bool) {
	// resolve compat aliases exactly like stdlibSource does — otherwise an
	// alias import (e.g. 'gui') would serve the go:embed copy while the
	// canonical name ('GUI') served the updated snapshot, and the two would
	// silently diverge in a selfupdated binary.
	if target, ok := stdlibAliases[name]; ok {
		name = target
	}
	loadSelfSnapshot()
	if snapshotFiles == nil {
		return nil, false
	}
	for _, key := range []string{"lib/" + name + ".oak", name + ".oak"} {
		if data, ok := snapshotFiles[key]; ok && len(data) > 0 {
			return data, true
		}
	}
	return nil, false
}
