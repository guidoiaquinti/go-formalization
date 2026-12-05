package runtime_test

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func reviewPrintHexDigits(width int, digits string) string {
	if width > len(digits) {
		digits = strings.Repeat("0", width-len(digits)) + digits
	}
	return "0x" + digits
}

func TestGoLeanPrintHexControl(t *testing.T) {
	fixtures := []struct {
		width int
		value uint64
		want  string
	}{
		{math.MinInt, 0, "0x0"},
		{0, 15, "0xf"},
		{1, 16, "0x10"},
		{2, 16, "0x10"},
		{3, 16, "0x010"},
		{2, 15, "0x0f"},
		{4, 0xab, "0x00ab"},
		{8, 0xdeadbeef, "0xdeadbeef"},
		{1, 0x1000, "0x1000"},
		{17, math.MaxUint64, "0x0ffffffffffffffff"},
		{98, 1, "0x" + strings.Repeat("0", 97) + "1"},
		{98, 0, "0x" + strings.Repeat("0", 98)},
	}
	direct := runtime.CaptureGoLeanPrintHex
	for _, impl := range []struct {
		name     string
		format   func(int, uint64) string
		failures int
	}{
		{"Go", direct, 0},
		{"omit prefix", func(width int, v uint64) string { return strings.TrimPrefix(direct(width, v), "0x") }, 12},
		{"count prefix toward width", func(width int, v uint64) string {
			if width <= 2 {
				return direct(0, v)
			}
			return direct(width-2, v)
		}, 6},
		{"truncate to width", func(width int, v uint64) string {
			digits := strconv.FormatUint(v, 16)
			if width > 0 && width < len(digits) {
				digits = digits[len(digits)-width:]
			}
			return reviewPrintHexDigits(width, digits)
		}, 2},
		{"uppercase digits", func(width int, v uint64) string {
			return reviewPrintHexDigits(width, strings.ToUpper(strconv.FormatUint(v, 16)))
		}, 5},
		{"ignore width", func(_ int, v uint64) string { return direct(0, v) }, 6},
		{"reverse digits", func(width int, v uint64) string {
			digits := []byte(strconv.FormatUint(v, 16))
			slices.Reverse(digits)
			return reviewPrintHexDigits(width, string(digits))
		}, 6},
	} {
		var bad []string
		for _, fixture := range fixtures {
			if got := impl.format(fixture.width, fixture.value); got != fixture.want {
				bad = append(bad, fmt.Sprintf("width=%d value=%d", fixture.width, fixture.value))
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
