package runtime_test

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanPrintFloat64Control(t *testing.T) {
	fixtures := []struct {
		bits uint64
		want string
	}{
		{0, "0"},
		{1 << 63, "-0"},
		{0x7ff0000000000000, "+Inf"},
		{0xfff0000000000000, "-Inf"},
		{0x7ff0000000000042, "NaN"},
		{0xfff8000000000033, "NaN"},
		{0x3ff0000000000001, "1.0000000000000002"},
		{math.Float64bits(1e6), "1e+06"},
		{math.Float64bits(1e-5), "1e-05"},
		{1, "5e-324"},
		{0x7fefffffffffffff, "1.7976931348623157e+308"},
	}
	for _, control := range []struct {
		name string
		run  func(float64) string
		want int
	}{
		{"pinned helper", runtime.CaptureGoLeanPrintFloat64, 0},
		{"use binary32", func(v float64) string { return strconv.FormatFloat(v, 'g', -1, 32) }, 3},
		{"use fixed format", func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }, 4},
		{"limit precision to six", func(v float64) string { return strconv.FormatFloat(v, 'g', 6, 64) }, 3},
		{"lose negative zero", func(v float64) string {
			if v == 0 {
				v = 0
			}
			return runtime.CaptureGoLeanPrintFloat64(v)
		}, 1},
		{"append newline", func(v float64) string { return runtime.CaptureGoLeanPrintFloat64(v) + "\n" }, 11},
	} {
		t.Run(control.name, func(t *testing.T) {
			mismatches := 0
			for _, fixture := range fixtures {
				got := control.run(math.Float64frombits(fixture.bits))
				if got != fixture.want {
					t.Logf("%016x: got %q, want %q", fixture.bits, got, fixture.want)
					mismatches++
				}
			}
			if mismatches != control.want {
				t.Fatalf("mismatches = %d, want %d", mismatches, control.want)
			}
		})
	}
}
