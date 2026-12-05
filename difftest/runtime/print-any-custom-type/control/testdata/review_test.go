package runtime_test

import (
	"math"
	"runtime"
	"strings"
	"testing"
)

type textProbe string
type truthProbe bool
type signedProbe int8
type addressProbe uintptr
type floatProbe float64
type complexProbe complex128

func TestGoLeanPrintAnyCustomTypeReview(t *testing.T) {
	fixtures := []struct {
		value any
		want  string
	}{
		{textProbe("\xff\"\nend\n"), "runtime_test.textProbe(\"\xff\"\n\tend\n\t\")"},
		{textProbe(""), "runtime_test.textProbe(\"\")"},
		{truthProbe(false), "runtime_test.truthProbe(false)"},
		{signedProbe(-128), "runtime_test.signedProbe(-128)"},
		{addressProbe(37), "runtime_test.addressProbe(37)"},
		{floatProbe(math.Copysign(0, -1)), "runtime_test.floatProbe(-0)"},
		{complexProbe(complex(3, -2)), "runtime_test.complexProbe(3-2i)"},
	}
	for _, probe := range []struct {
		name   string
		mutate func(string) string
		want   int
	}{
		{"pinned helper", func(s string) string { return s }, 0},
		{"omit newline indentation", strings.NewReplacer("\n\t", "\n").Replace, 1},
		{"replace invalid string bytes", strings.NewReplacer("\xff", "�").Replace, 1},
		{"format uintptr as hexadecimal", strings.NewReplacer("(37)", "(0x25)").Replace, 1},
		{"lose negative zero", strings.NewReplacer("(-0)", "(0)").Replace, 1},
		{"wrap complex output twice", strings.NewReplacer("(3-2i)", "((3-2i))").Replace, 1},
		{"omit the type name", func(s string) string { return s[strings.IndexByte(s, '('):] }, 7},
	} {
		t.Run(probe.name, func(t *testing.T) {
			mismatches := 0
			for _, fixture := range fixtures {
				got := probe.mutate(runtime.CaptureGoLeanPrintAnyCustomType(fixture.value, 256))
				if got != fixture.want {
					t.Logf("%T: got %q, want %q", fixture.value, got, fixture.want)
					mismatches++
				}
			}
			if mismatches != probe.want {
				t.Fatalf("mismatches = %d, want %d", mismatches, probe.want)
			}
		})
	}
}
