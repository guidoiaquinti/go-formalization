package runtime_test

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanMarkBitsIndependent(t *testing.T) {
	if strconv.IntSize != 64 {
		t.Fatal("review fixture requires 64-bit uintptr")
	}
	raw := [3]uint8{0x81, 0x28, 0xac}
	marked, indices, masks, correctByte := runtime.GoLeanMarkBitsIndependentTrace(&raw)
	if marked != [3]bool{false, true, false} || indices != [3]uintptr{^uintptr(0), 0, 1} ||
		masks != [3]uint8{128, 1, 2} || !correctByte || raw != [3]uint8{0x41, 0x29, 0xac} {
		t.Fatalf("two-byte trace got %v %v %v %t %x", marked, indices, masks, correctByte, raw)
	}
	for _, r := range []struct {
		mask         uint8
		index        uint64
		marked       bool
		set, cleared uint8
		offset       int
		next         uint8
		nextIndex    uint64
	}{
		{0x80, math.MaxUint64, true, 0x81, 1, 1, 1, 0},
		{0x81, 1 << 32, true, 0x81, 0, 0, 2, 1<<32 + 1},
		{0x06, 7, false, 0x87, 0x81, 0, 12, 8},
		{0, 2, false, 0x81, 0x81, 0, 0, 3},
	} {
		b := [2]uint8{0x81, 0x5a}
		m, s, plain, c, off, next, idx := runtime.GoLeanMarkBits(&b, r.mask, uintptr(r.index))
		if m != r.marked || s != r.set || plain != r.set || c != r.cleared ||
			off != r.offset || next != r.next || uint64(idx) != r.nextIndex || b[1] != 0x5a {
			t.Fatalf("mask %#x: unexpected receipt (%t,%x,%x,%x,%d,%x,%d) and backing %x",
				r.mask, m, s, plain, c, off, next, idx, b)
		}
	}
}
