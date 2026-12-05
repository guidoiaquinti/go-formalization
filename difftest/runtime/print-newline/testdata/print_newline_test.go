package runtime_test

import (
	"runtime"
	"testing"
)

func TestGoLeanPrintNewline(t *testing.T) {
	for _, test := range []struct {
		prefix string
		spare  int
		want   string
	}{
		{"", 1, "\n"},
		{"prefix", 1, "prefix\n"},
		{"\xff\x00\r\n", 17, "\xff\x00\r\n\n"},
		{"full", 0, "full"},
	} {
		got := runtime.CaptureGoLeanPrintNewline(test.prefix, test.spare)
		if got != test.want {
			t.Errorf("prefix %q, spare %d: got %q, want %q", test.prefix, test.spare, got, test.want)
		}
	}
}
