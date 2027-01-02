package runtime

import (
	"math/rand"
	"testing"
)

// Bytecode operands are little-endian; failed reads must not advance the PC.
func TestVMFetchOperands(t *testing.T) {
	for _, tc := range []struct {
		name string
		code []byte
		pc   int
		wide bool
		want int
	}{
		{"u16", []byte{0, 0x34, 0x12}, 1, false, 0x1234},
		{"u16-high", []byte{0xff, 0xff}, 0, false, 65535},
		{"i32", []byte{0, 0x78, 0x56, 0x34, 0x12}, 1, true, 0x12345678},
		{"i32-negative", []byte{0xff, 0xff, 0xff, 0xff}, 0, true, -1},
		{"i32-min", []byte{0, 0, 0, 0x80}, 0, true, -2147483648},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vm := &VM{chunk: &bytecodeChunk{code: tc.code}, pc: tc.pc}
			got, size := 0, 2
			if tc.wide {
				got, size = vm.fetchI32(), 4
			} else {
				got = vm.fetchU16()
			}
			if got != tc.want || vm.pc != tc.pc+size {
				t.Fatalf("got %d pc %d; want %d pc %d", got, vm.pc, tc.want, tc.pc+size)
			}
		})
	}
	for _, wide := range []bool{false, true} {
		width := 2
		if wide {
			width = 4
		}
		for size := 0; size < width; size++ {
			vm := &VM{chunk: &bytecodeChunk{code: make([]byte, size)}}
			func() {
				defer func() {
					if recover() == nil || vm.pc != 0 {
						t.Errorf("wide=%v size=%d: expected bounds panic and unchanged PC, got PC=%d", wide, size, vm.pc)
					}
				}()
				if wide {
					vm.fetchI32()
				} else {
					vm.fetchU16()
				}
			}()
		}
	}
}

// Compare decoding and PC changes with the former implementation, including
// out-of-range starting offsets and truncated operands. Exact Go panic text is
// not part of the bytecode contract; both implementations must panic alike.
func TestVMFetchOperandsDifferential(t *testing.T) {
	type outcome struct {
		value, pc int
		panicked  bool
	}
	run := func(code []byte, pc int, wide, legacy bool) (result outcome) {
		vm := &VM{chunk: &bytecodeChunk{code: code}, pc: pc}
		defer func() {
			result.pc = vm.pc
			result.panicked = recover() != nil
		}()
		if legacy {
			if wide {
				b := vm.chunk.code
				result.value = int(int32(b[vm.pc]) | int32(b[vm.pc+1])<<8 | int32(b[vm.pc+2])<<16 | int32(b[vm.pc+3])<<24)
				vm.pc += 4
			} else {
				lo := vm.chunk.code[vm.pc]
				hi := vm.chunk.code[vm.pc+1]
				vm.pc += 2
				result.value = int(lo) | int(hi)<<8
			}
		} else if wide {
			result.value = vm.fetchI32()
		} else {
			result.value = vm.fetchU16()
		}
		return result
	}
	rng := rand.New(rand.NewSource(42))
	for length := 0; length <= 128; length++ {
		data := make([]byte, length)
		if _, err := rng.Read(data); err != nil {
			t.Fatal(err)
		}
		for pc := -1; pc <= length+1; pc++ {
			for _, wide := range []bool{false, true} {
				old, current := run(data, pc, wide, true), run(data, pc, wide, false)
				if old != current {
					t.Fatalf("length=%d pc=%d wide=%v old=%+v current=%+v", length, pc, wide, old, current)
				}
			}
		}
	}
}
