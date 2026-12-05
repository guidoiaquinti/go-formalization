package runtime_test

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanPrintComplex64Review(t *testing.T) {
	fixtures := []struct {
		real, imag uint32
		want       string
	}{
		{0, 0, "(0+0i)"},
		{0x80000000, 0x80000000, "(-0-0i)"},
		{0x3f800001, 0xbf800001, "(1.0000001-1.0000001i)"},
		{1, 0x7f7fffff, "(1e-45+3.4028235e+38i)"},
		{0, 0x7f800000, "(0+Infi)"},
		{0x7f800000, 0xff800000, "(+Inf-Infi)"},
		{0x7fc00000, 0xffc00001, "(NaN+NaNi)"},
		{0xbf800000, 0x3f800000, "(-1+1i)"},
	}
	widthFailures, plusFailures := 0, 0
	for _, f := range fixtures {
		re, im := math.Float32frombits(f.real), math.Float32frombits(f.imag)
		value := complex(re, im)
		if got := runtime.CaptureGoLeanPrintComplex64(value); got != f.want {
			t.Errorf("%08x,%08x: got %q, want %q", f.real, f.imag, got, f.want)
		}
		if strconv.FormatComplex(complex128(value), 'g', -1, 128) != f.want {
			widthFailures++
		}
		left := strconv.FormatFloat(float64(re), 'g', -1, 32)
		right := strconv.FormatFloat(float64(im), 'g', -1, 32)
		if fmt.Sprintf("(%s+%si)", left, right) != f.want {
			plusFailures++
		}
	}
	if widthFailures != 2 || plusFailures != 4 {
		t.Fatalf("mutation failures: widened precision %d; unconditional plus %d", widthFailures, plusFailures)
	}
	t.Logf("%d literal outputs passed; widened precision failed %d, unconditional plus failed %d.",
		len(fixtures), widthFailures, plusFailures)
}
