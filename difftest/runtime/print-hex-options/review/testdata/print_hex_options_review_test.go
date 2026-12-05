package runtime_test

import (
	"math"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPrintHexOptionsReview(t *testing.T) {
	cases := []struct {
		prefix bool
		width  int
		value  uint64
		want   string
	}{
		{false, -10, 0, "0"},
		{true, 0, 0, "0x0"},
		{false, 0, 10, "a"},
		{true, 2, 15, "0x0f"},
		{true, 1, 16, "0x10"},
		{false, 1, 256, "100"},
		{true, 17, math.MaxUint64, "0x0ffffffffffffffff"},
		{true, 98, 1, "0x" + strings.Repeat("0", 97) + "1"},
	}
	for _, c := range cases {
		got := runtime.CaptureGoLeanPrintHexOptions(c.prefix, c.width, c.value)
		if got != c.want {
			t.Fatalf("printhexopts(%t, %d, %d) = %q, want %q", c.prefix, c.width, c.value, got, c.want)
		}
	}
	t.Log("Eight hexadecimal controls passed, including lowercase, uncut wide values and padding independent of prefix.")
}
