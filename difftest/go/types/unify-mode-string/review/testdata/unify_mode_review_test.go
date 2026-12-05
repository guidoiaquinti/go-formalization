package types

import (
	"strconv"
	"testing"
)

func TestGoLeanUnifyModeReview(t *testing.T) {
	high, max := "mode 2147483648", "mode 4294967295"
	if strconv.IntSize == 64 {
		high, max = "mode 9223372036854775808", "mode 18446744073709551615"
	}
	cases := []struct {
		value unifyMode
		want  string
	}{
		{0, "inexact"},
		{assign, "assign"},
		{exact, "exact"},
		{assign | exact, "assign, exact"},
		{4, "mode 4"},
		{5, "mode 5"},
		{7, "mode 7"},
		{10, "mode 10"},
		{1 << (strconv.IntSize - 1), high},
		{^unifyMode(0), max},
	}
	for _, c := range cases {
		if got := c.value.String(); got != c.want {
			t.Errorf("unifyMode(%d).String() = %q, want %q", uint(c.value), got, c.want)
		}
	}
	t.Logf("%d independent literal mode expectations passed", len(cases))
}
