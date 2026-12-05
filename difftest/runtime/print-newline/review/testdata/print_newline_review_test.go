package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanPrintNewlineReview(t *testing.T) {
	cases := []struct {
		prefix string
		spare  int
		want   string
	}{
		{"", 0, ""},
		{"a\x00\xff", 0, "a\x00\xff"},
		{"a\x00\xff", 1, "a\x00\xff\n"},
		{"é\n", 8, "é\n\n"},
	}
	var unconditionalFailures, overwriteFailures int
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintNewline(c.prefix, c.spare); got != c.want {
			t.Fatalf("prefix %x, spare %d: got %x, want %x", c.prefix, c.spare, got, c.want)
		}
		if c.prefix+"\n" != c.want {
			unconditionalFailures++
		}
		if c.spare > 0 && "\n" != c.want {
			overwriteFailures++
		}
	}
	if unconditionalFailures != 2 || overwriteFailures != 2 {
		t.Fatalf("unexpected failure counts: append=%d overwrite=%d", unconditionalFailures, overwriteFailures)
	}
	t.Log("Four newline buffer controls passed. Unconditional append and replacing the prefix each failed two.")
}
