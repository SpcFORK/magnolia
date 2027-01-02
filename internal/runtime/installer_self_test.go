package runtime

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installerTestFile(t *testing.T, data []byte) *os.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "image")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func installerTestPack(base []byte, entry, metadata, bundle string) []byte {
	var data bytes.Buffer
	data.WriteByte(0x82)
	put := func(s string) {
		data.WriteByte(0xdb)
		_ = binary.Write(&data, binary.BigEndian, uint32(len(s)))
		data.WriteString(s)
	}
	put(packedSourceEntry)
	put(entry)
	put(installerSelfMetadata)
	put(metadata)
	output := append([]byte(nil), base...)
	output = append(output, []byte(fmt.Sprintf("%24s%s", bundle, PackFileMagicBytes))...)
	output = append(output, data.Bytes()...)
	output = append(output, []byte(fmt.Sprintf("%24d%s", data.Len(), packedVFSMagic))...)
	return output
}

func TestInstallerSelfImageBoundaries(t *testing.T) {
	base := []byte("clean runtime bytes")
	hash := sha256.Sum256(base)
	metadata := fmt.Sprintf("v1\n%d\n%x\n-1", len(base), hash)
	image := installerTestPack(base, "installer/main.oak", metadata, "0")
	out, offset, digest, err := installerBaseImage(installerTestFile(t, image))
	if err != nil || !bytes.Equal(out, base) || offset != -1 || digest != fmt.Sprintf("%x", hash) {
		t.Fatalf("valid image: %v %d %s", err, offset, digest)
	}
	out, offset, digest, err = installerBaseImage(installerTestFile(t, base))
	if err != nil || !bytes.Equal(out, base) || offset != -1 || digest != "" {
		t.Fatalf("clean runtime: %v", err)
	}
	for name, data := range map[string][]byte{
		"wrong length":     installerTestPack(base, "installer/main.oak", fmt.Sprintf("v1\n%d\n%x\n-1", len(base)+1, hash), "0"),
		"missing metadata": installerTestPack(base, "installer/main.oak", "", "0"),
		"wrong entry":      installerTestPack(base, "other.oak", metadata, "0"),
		"bad digest":       installerTestPack(base, "installer/main.oak", fmt.Sprintf("v1\n%d\n%s\n-1", len(base), strings.Repeat("z", 64)), "0"),
		"bad offset":       installerTestPack(base, "installer/main.oak", fmt.Sprintf("v1\n%d\n%x\n%d", len(base), hash, len(base)), "0"),
		"nonzero bundle":   installerTestPack(base, "installer/main.oak", metadata, "1"),
		"snapshot":         append(append([]byte(nil), base...), []byte("mgsnap\x01\x00\x00\x00")...),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, _, err := installerBaseImage(installerTestFile(t, data)); err == nil {
				t.Fatal("invalid image accepted")
			}
		})
	}
}
