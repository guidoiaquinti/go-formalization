package runtime_test

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanPrintUintReview(t *testing.T) {
	cases := []struct {
		value uint64
		want  string
	}{
		{0, "0"},
		{9, "9"},
		{10, "10"},
		{math.MaxInt64, "9223372036854775807"},
		{1 << 63, "9223372036854775808"},
		{9_999_999_999_999_999_999, "9999999999999999999"},
		{10_000_000_000_000_000_000, "10000000000000000000"},
		{math.MaxUint64, "18446744073709551615"},
	}
	signedFailures := 0
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintUint(c.value); got != c.want {
			t.Fatalf("printuint(%d) = %q, want %q", c.value, got, c.want)
		}
		if strconv.FormatInt(int64(c.value), 10) != c.want {
			signedFailures++
		}
	}
	if signedFailures != 4 {
		t.Fatalf("signed conversion failed %d cases, want 4", signedFailures)
	}
	t.Log("Eight unsigned output controls passed. Signed conversion failed four.")
}
