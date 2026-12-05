package runtime_test

import (
	"math"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanPrintIntReview(t *testing.T) {
	cases := []struct {
		value int64
		want  string
	}{
		{math.MinInt64, "-9223372036854775808"},
		{-1000, "-1000"},
		{-999, "-999"},
		{-1, "-1"},
		{0, "0"},
		{9, "9"},
		{10, "10"},
		{math.MaxInt64, "9223372036854775807"},
	}
	unsignedFailures := 0
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintInt(c.value); got != c.want {
			t.Fatalf("printint(%d) = %q, want %q", c.value, got, c.want)
		}
		if strconv.FormatUint(uint64(c.value), 10) != c.want {
			unsignedFailures++
		}
	}
	if unsignedFailures != 4 {
		t.Fatalf("unsigned formatter failed %d controls, want 4", unsignedFailures)
	}
	t.Log("Eight signed output controls passed. Using the unsigned conversion directly failed four.")
}
