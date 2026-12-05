package runtime_test

import (
	"math/bits"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPrintUintptrReview(t *testing.T) {
	cases := []struct {
		width int
		value uintptr
		want  string
	}{
		{0, 0, "0x0"},
		{4, 10, "0x000a"},
		{1, 0x100, "0x100"},
		{bits.UintSize/4 + 1, ^uintptr(0), "0x0" + strings.Repeat("f", bits.UintSize/4)},
		{0, 1, "0x1"},
	}
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintUintptr(c.width, c.value); got != c.want {
			t.Fatalf("printuintptr(%x) at width %d = %q, want %q", c.value, c.width, got, c.want)
		}
	}
	t.Log("Five native-word controls passed, including maximum, zero padding and a subsequent narrow width.")
}
