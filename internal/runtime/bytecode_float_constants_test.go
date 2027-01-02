package runtime

import (
	"math"
	"testing"
)

func TestBytecodeFloatConstantIdentity(t *testing.T) {
	positiveZero, negativeZero := 0.0, math.Copysign(0, -1)
	for _, values := range [][]float64{{positiveZero, negativeZero}, {negativeZero, positiveZero}} {
		co := newCompiler()
		first, second := co.addFloat(values[0]), co.addFloat(values[1])
		if first == second {
			t.Fatal("positive and negative zero shared a constant pool entry")
		}
		for i, index := range []int{first, second} {
			if math.Float64bits(co.constants[index].f) != math.Float64bits(values[i]) {
				t.Fatalf("entry %d has bits %x, want %x", index, math.Float64bits(co.constants[index].f), math.Float64bits(values[i]))
			}
			if got := co.addFloat(values[i]); got != index {
				t.Fatalf("identical value duplicated: got %d want %d", got, index)
			}
		}
	}
	co := newCompiler()
	nanA := math.Float64frombits(0x7ff8000000000001)
	nanB := math.Float64frombits(0x7ff8000000000002)
	if a, b := co.addFloat(nanA), co.addFloat(nanB); a == b || co.addFloat(nanA) != a {
		t.Fatal("NaN constant identities are not interned by representation")
	}
}

func TestBytecodeFloatConstantLoadPreservesZeroSign(t *testing.T) {
	// Constant pools in existing .mgb files encode floats as decimal text.
	data := []byte{2, 0, 0, 0,
		byte(constFloat), 2, 0, 0, 0, '-', '0',
		byte(constFloat), 1, 0, 0, 0, '0'}
	pool, err := deserializeConstantPool(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(pool) != 2 || !math.Signbit(pool[0].f) || math.Signbit(pool[1].f) {
		t.Fatalf("zero signs lost while loading: %+v", pool)
	}
}
