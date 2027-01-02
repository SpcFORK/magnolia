package main

import (
	"strconv"
	"sync"
	"testing"
)

// Each goroutine owns its map; only the generated runtime's integer-string
// cache is shared. This checks cold concurrent block initialization under -race.
func TestIntObjectKeysConcurrent(t *testing.T) {
	keys := []int{-2147483648, -3, -1, 0, 7, 63, 64, 99, 100, 127, 128, 191, 192, 1024, 8191, 8192, 9001, 2147483647}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for worker := 0; worker < 32; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			obj := OakValue(OakObject{})
			<-start
			for i := 0; i < len(keys)*4; i++ {
				k := keys[(i+worker)%len(keys)]
				if got, want := mgIntStr(k), strconv.Itoa(k); got != want {
					t.Errorf("key %d: %q != %q", k, got, want)
				}
				__oak_setv(obj, k, 7)
				if got := __oak_acc(obj, k); got != 7 {
					t.Errorf("key %d: got %v, want 7", k, got)
				}
				__oak_setv(obj, k, __oak_empty)
				if got := __oak_acc(obj, k); got != nil {
					t.Errorf("deleted key %d: got %v", k, got)
				}
			}
		}(worker)
	}
	close(start)
	wg.Wait()
}

func TestSetDeleteNonIntegerKeyTypes(t *testing.T) {
	cases := []struct {
		key  OakValue
		want string
	}{
		{"label", "label"},
		{OakAtom("atom"), "atom"},
		{float64(1.5), "1.5"},
		{true, "true"},
	}
	for _, tc := range cases {
		obj := OakObject{}
		__oak_setv(obj, tc.key, 7)
		if len(obj) != 1 || obj[tc.want] != 7 || __oak_acc(obj, tc.key) != 7 {
			t.Errorf("set key %#v: got %#v", tc.key, obj)
		}
		__oak_setv(obj, tc.key, __oak_empty)
		if len(obj) != 0 {
			t.Errorf("delete key %#v: got %#v", tc.key, obj)
		}
	}
}

// One operation is an insert followed by a delete. The first conversion is
// performed before timing to isolate the warm runtime path from cache setup.
func benchSetDelete(b *testing.B, k OakValue) {
	obj := OakValue(OakObject{})
	__oak_setv(obj, k, 7)
	__oak_setv(obj, k, __oak_empty)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		__oak_setv(obj, k, 7)
		__oak_setv(obj, k, __oak_empty)
	}
}

func BenchmarkSetDeleteSmall(b *testing.B)    { benchSetDelete(b, int(7)) }
func BenchmarkSetDeleteCached(b *testing.B)   { benchSetDelete(b, int(1024)) }
func BenchmarkSetDeleteLarge(b *testing.B)    { benchSetDelete(b, int(9001)) }
func BenchmarkSetDeleteNegative(b *testing.B) { benchSetDelete(b, int(-3)) }
func BenchmarkSetDeleteString(b *testing.B)  { benchSetDelete(b, "item") }
