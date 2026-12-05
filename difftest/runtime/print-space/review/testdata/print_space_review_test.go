package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanPrintSpaceReview(t *testing.T) {
	cases := []struct {
		prefix string
		spare  int
		want   string
	}{
		{"", 1, " "},
		{"\xff\x00", 0, "\xff\x00"},
		{"\xff\x00", 1, "\xff\x00 "},
		{"end ", 3, "end  "},
	}
	var noSpaceFailures, newlineFailures int
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintSpace(c.prefix, c.spare); got != c.want {
			t.Fatalf("prefix %x, space %d: got %x, want %x", c.prefix, c.spare, got, c.want)
		}
		if c.prefix != c.want {
			noSpaceFailures++
		}
		if c.spare > 0 && c.prefix+"\n" != c.want {
			newlineFailures++
		}
	}
	if noSpaceFailures != 3 || newlineFailures != 3 {
		t.Fatalf("unexpected failure counts: omitted=%d newline=%d", noSpaceFailures, newlineFailures)
	}
	t.Log("Four space buffer controls passed. Omitting the space or writing a newline each failed three.")
}
