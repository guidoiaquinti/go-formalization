package runtime_test

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanPrintFloat32Review(t *testing.T) {
	cases := []struct {
		bits uint32
		want string
	}{
		{0, "0"},
		{0x80000000, "-0"},
		{1, "1e-45"},
		{0x3f800001, "1.0000001"},
		{0x7f7fffff, "3.4028235e+38"},
		{0x7f800000, "+Inf"},
		{0xff800000, "-Inf"},
		{0xffc00001, "NaN"},
	}
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintFloat32(math.Float32frombits(c.bits)); got != c.want {
			t.Fatalf("printfloat32(%08x) = %q, want %q", c.bits, got, c.want)
		}
	}
	finite := math.Float32frombits(0x3f800001)
	if strconv.FormatFloat(float64(finite), 'g', -1, 64) == "1.0000001" {
		t.Fatal("finite precision witness did not distinguish binary64 formatting")
	}
	t.Log("Eight binary32 controls passed, including a finite value that distinguishes binary64 formatting.")
}
