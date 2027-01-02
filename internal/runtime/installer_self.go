package runtime

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const installerSelfMetadata = "payload/self-image-v1"
const installerMaxImage = 128 << 20

// installerBaseImage accepts only a plain executable or an installer trailer
// with a zero-length bundle and explicit metadata bound to its prefix. It never
// mistakes another packed application for a clean runtime.
func installerBaseImage(f *os.File) ([]byte, int64, string, error) {
	stat, err := f.Stat()
	if err != nil {
		return nil, 0, "", err
	}
	size := stat.Size()
	if size < 1 || size > installerMaxImage {
		return nil, 0, "", fmt.Errorf("executable size is invalid")
	}
	end, files, err := readPackedVFSTrailer(f, size)
	if err != nil {
		return nil, 0, "", err
	}
	length, offset, digest := size, int64(-1), ""
	if files != nil {
		if string(files[packedSourceEntry]) != "installer/main.oak" {
			return nil, 0, "", fmt.Errorf("not a Magnolia installer image")
		}
		parts := strings.Split(string(files[installerSelfMetadata]), "\n")
		if len(parts) != 4 || parts[0] != "v1" {
			return nil, 0, "", fmt.Errorf("installer self-image metadata missing or malformed")
		}
		length, err = strconv.ParseInt(parts[1], 10, 64)
		if err != nil || length < 1 || length != end-32 {
			return nil, 0, "", fmt.Errorf("installer image boundary mismatch")
		}
		hash, e := hex.DecodeString(parts[2])
		if e != nil || len(hash) != sha256.Size || parts[2] != strings.ToLower(parts[2]) {
			return nil, 0, "", fmt.Errorf("invalid installer image digest")
		}
		digest = parts[2]
		offset, err = strconv.ParseInt(parts[3], 10, 64)
		if err != nil || offset < -1 || offset >= length {
			return nil, 0, "", fmt.Errorf("invalid executable patch offset")
		}
		marker := make([]byte, 32)
		if _, err = f.ReadAt(marker, end-32); err != nil {
			return nil, 0, "", err
		}
		if string(marker[24:]) != PackFileMagicBytes || strings.TrimSpace(string(marker[:24])) != "0" {
			return nil, 0, "", fmt.Errorf("invalid installer bundle boundary")
		}
	} else if size >= 10 {
		tail := make([]byte, 10)
		if _, err := f.ReadAt(tail, size-10); err != nil {
			return nil, 0, "", err
		}
		if bytes.Equal(tail[2:], []byte(PackFileMagicBytes)) || bytes.Equal(tail[2:], []byte(packedVFSMagic)) || bytes.Equal(tail, []byte("mgsnap\x01\x00\x00\x00")) {
			return nil, 0, "", fmt.Errorf("packed or self-updated image is not a clean runtime")
		}
	}
	data := make([]byte, int(length))
	if _, err = f.ReadAt(data, 0); err != nil {
		return nil, 0, "", err
	}
	return data, offset, digest, nil
}

func (c *Context) rtInstallerSelfBase(_ []Value) (Value, *runtimeError) {
	path, err := os.Executable()
	if err != nil {
		return errObj(err.Error()), nil
	}
	f, err := os.Open(path)
	if err != nil {
		return errObj(err.Error()), nil
	}
	defer f.Close()
	data, offset, digest, err := installerBaseImage(f)
	if err != nil {
		return errObj(err.Error()), nil
	}
	return ObjectValue{"type": AtomValue("ok"), "value": MakeString(string(data)), "restoreOffset": IntValue(offset), "sha256": MakeString(digest)}, nil
}

func (c *Context) rtInstallerSHA256(args []Value) (Value, *runtimeError) {
	if e := c.requireArgLen("___runtime_installer_sha256", args, 1); e != nil {
		return nil, e
	}
	data, ok := args[0].(*StringValue)
	if !ok {
		return nil, &runtimeError{reason: "installer digest expects a byte string"}
	}
	sum := sha256.Sum256([]byte(data.stringContent()))
	return MakeString(hex.EncodeToString(sum[:])), nil
}
