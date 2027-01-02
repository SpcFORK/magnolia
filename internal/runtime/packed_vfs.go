package runtime

import (
	"io"

	"github.com/spcfork/magnolia/internal/packvfs"
)

const packedVFSMagic = packvfs.Magic
const maxPackedVFSBytes = packvfs.MaxBytes

func readPackedVFSTrailer(file io.ReaderAt, size int64) (int64, map[string][]byte, error) {
	return packvfs.ReadTrailer(file, size)
}

func decodePackedVFSFiles(data []byte) (map[string][]byte, error) {
	return packvfs.DecodeFiles(data)
}

// The selected native CLI consumes only readFile. Keep this VFS read-only:
// the original classes/movie cannot be replaced by a write from Oak code.
func packedVFSValue(files map[string][]byte) ObjectValue {
	return ObjectValue{
		"readFile": BuiltinFnValue{name: "packedVFS.readFile", fn: func(args []Value) (Value, *runtimeError) {
			if len(args) != 1 {
				return nil, &runtimeError{reason: "packed VFS readFile expects one path"}
			}
			path, ok := args[0].(*StringValue)
			if !ok {
				return nil, &runtimeError{reason: "packed VFS path must be a string"}
			}
			if data, found := files[path.stringContent()]; found {
				return MakeString(string(data)), nil
			}
			return null, nil
		}},
	}
}
