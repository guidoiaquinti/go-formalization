package runtime_test

import (
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanFunctionInfoEntryControl(t *testing.T) {
	if runtime.GOARCH == "wasm" {
		t.Skip("native contiguous text only")
	}
	max := ^uintptr(0)
	// Nonconstant uint64 values can be projected to either native word size.
	var highBase, highResult uint64 = 0x1234567890, 0x1234567893
	var crossed32 uint64 = 0x100001233
	fixtures := []struct {
		base     uintptr
		offset   uint32
		expected uintptr
	}{
		{0, 0, 0},
		{max, 1, 0},
		{max - 1, 4, 2},
		{7, 0x80000000, 0x80000007},
		{0x1234, 0xffffffff, uintptr(crossed32)},
		{uintptr(highBase), 3, uintptr(highResult)},
	}
	controls := []struct {
		name                   string
		run                    func(uintptr, uint32) uintptr
		failures32, failures64 int
	}{
		{"pinned", runtime.GoLeanFunctionInfoEntry, 0, 0},
		{"sign-extend", func(base uintptr, off uint32) uintptr { return base + uintptr(int32(off)) }, 0, 2},
		{"truncate to 32 bits", func(base uintptr, off uint32) uintptr { return uintptr(uint32(base) + off) }, 0, 2},
		{"saturate", func(base uintptr, off uint32) uintptr {
			if max-base < uintptr(off) {
				return max
			}
			return base + uintptr(off)
		}, 3, 2},
		{"omit base", func(_ uintptr, off uint32) uintptr { return uintptr(off) }, 5, 5},
	}
	for _, control := range controls {
		failures := 0
		for _, w := range fixtures {
			got := control.run(w.base, w.offset)
			if got != w.expected {
				failures++
				if control.name == "pinned" {
					t.Logf("%#x + %#x: got %#x, want %#x", w.base, w.offset, got, w.expected)
				}
			}
		}
		want := control.failures64
		if strconv.IntSize == 32 {
			want = control.failures32
		}
		if failures != want {
			t.Errorf("%s: got %d failures, want %d", control.name, failures, want)
		}
	}
}
