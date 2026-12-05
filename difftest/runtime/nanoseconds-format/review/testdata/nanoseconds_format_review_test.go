package runtime_test

import (
	"bytes"
	"runtime"
	"testing"
)

func TestGoLeanNanosecondsFormatReview(t *testing.T) {
	cases := []struct {
		ns   uint64
		want string
	}{
		{999, "0"},
		{1000, "0.001"},
		{99_999, "0.099"},
		{100_000, "0.10"},
		{999_999, "0.99"},
		{1_000_000, "1.0"},
		{9_999_999, "9.9"},
		{10_000_000, "10"},
	}
	for _, c := range cases {
		buffer := bytes.Repeat([]byte{'#'}, 24)
		want := len(buffer) - len(c.want)
		if c.ns < 1000 {
			want = 0
		}
		got := runtime.GoLeanFmtNSAsMS(buffer, c.ns)
		if string(got) != c.want || &got[0] != &buffer[want] {
			t.Fatalf("%d ns: got %q or wrong placement, want %q at %d", c.ns, got, c.want, want)
		}
		for i, b := range buffer {
			if (i < want || i >= want+len(c.want)) && b != '#' {
				t.Fatalf("%d ns: changed unused byte %d", c.ns, i)
			}
		}
	}
	t.Log("Eight formatting and buffer placement controls passed.")
}
