package wasm

import "testing"

// Binary fixtures mirror engine_test.go's builders; benchmarks establish the
// decode/validate/instantiate/execute baseline the optimization lab needs
// before any engine performance work is attempted.

func bench42() []byte {
	return single(none, one32, []byte{0x41, 42, 0x0b}, nil, nil)
}

func benchSum(n uint32) []byte {
	// (func (param i32) (result i32) loop: sum 1..n with two locals)
	body := []byte{1, 2, 0x7f, // 2 i32 locals (one group)
		0x02, 0x40, 0x03, 0x40,
		0x20, 0, 0x45, 0x0d, 1,
		0x20, 2, 0x20, 0, 0x6a, 0x21, 2,
		0x20, 0, 0x41, 1, 0x6b, 0x21, 0,
		0x0c, 0, 0x0b, 0x0b, 0x20, 2, 0x0b}
	return mod(typeSection(one32, one32), sec(3, []byte{1, 0}),
		sec(7, []byte{1, 4, 'm', 'a', 'i', 'n', 0, 0}), bodySection(body))
}

func BenchmarkDecode42(b *testing.B) {
	bin := bench42()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Decode(bin); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInstantiateCall42(b *testing.B) {
	bin := bench42()
	m, err := Decode(bin)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		instance, err := m.Instantiate()
		if err != nil {
			b.Fatal(err)
		}
		if _, err := instance.Call("main"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkExecuteSum1000(b *testing.B) {
	bin := benchSum(1000)
	m, err := Decode(bin)
	if err != nil {
		b.Fatal(err)
	}
	instance, err := m.Instantiate()
	if err != nil {
		b.Fatal(err)
	}
	out, err := instance.Call("main", Int32(1000))
	if err != nil || out[0] != Int32(500500) {
		b.Fatalf("fixture broken: %v %v", out, err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := instance.Call("main", Int32(1000)); err != nil {
			b.Fatal(err)
		}
	}
}
