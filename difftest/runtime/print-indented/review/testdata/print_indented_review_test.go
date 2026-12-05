package runtime_test

import (
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanPrintIndentedReview(t *testing.T) {
	const mixed = "\xffA\r\n\n\t\x00\n\x80B\n"
	const indented = "\xffA\r\n\t\n\t\t\x00\n\t\x80B\n\t"
	cases := []struct{ input, want string }{
		{"", ""},
		{"\r\t\x00", "\r\t\x00"},
		{"\n", "\n\t"},
		{"A\n\n", "A\n\t\n\t"},
		{mixed, indented},
		{"e\xcc\x81\xe2\nβ", "e\xcc\x81\xe2\n\tβ"},
		{strings.Repeat("\n", 64), strings.Repeat("\n\t", 64)},
	}
	tailFailures, firstFailures, utf8Failures := 0, 0, 0
	for _, c := range cases {
		if got := runtime.CaptureGoLeanPrintIndented(c.input); got != c.want {
			t.Errorf("%x: got %x, want %x", c.input, got, c.want)
		}
		candidate := strings.ReplaceAll(c.input, "\n", "\n\t")
		if strings.HasSuffix(c.input, "\n") {
			candidate = strings.TrimSuffix(candidate, "\t")
		}
		if candidate != c.want {
			tailFailures++
		}
		if strings.Replace(c.input, "\n", "\n\t", 1) != c.want {
			firstFailures++
		}
		if strings.ReplaceAll(strings.ToValidUTF8(c.input, "�"), "\n", "\n\t") != c.want {
			utf8Failures++
		}
	}
	for i := 0; i <= len(mixed); i++ {
		a := runtime.CaptureGoLeanPrintIndented(mixed[:i])
		b := runtime.CaptureGoLeanPrintIndented(mixed[i:])
		if a+b != indented {
			t.Errorf("split at byte %d: got %x, want %x", i, a+b, indented)
		}
	}
	if tailFailures != 4 || firstFailures != 3 || utf8Failures != 2 {
		t.Fatalf("mutation failures: omitted trailing tab %d; first newline only %d; replaced invalid UTF-8 %d",
			tailFailures, firstFailures, utf8Failures)
	}
	t.Logf("%d literal controls and %d split positions passed; mutants failed %d, %d, and %d.",
		len(cases), len(mixed)+1, tailFailures, firstFailures, utf8Failures)
}
