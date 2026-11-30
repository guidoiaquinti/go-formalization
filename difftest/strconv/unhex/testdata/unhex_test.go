package strconv_test

import (
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanUnhex(t *testing.T) {
	for n := range 256 {
		v, ok := strconv.GoLeanUnhex(byte(n))
		want := strings.IndexByte("0123456789abcdef", byte(n))
		if want < 0 {
			if i := strings.IndexByte("ABCDEF", byte(n)); i >= 0 {
				want = 10 + i
			}
		}
		if ok != (want >= 0) || (ok && v != rune(want)) || (!ok && v != 0) {
			t.Fatalf("unhex(%#02x) = (%d, %t), digit lookup = %d", n, v, ok, want)
		}
	}
}
