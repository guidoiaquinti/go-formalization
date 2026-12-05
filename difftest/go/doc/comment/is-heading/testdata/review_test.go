package comment

import (
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func TestGoLeanReviewIsHeading(t *testing.T) {
	fixtures := []struct {
		line string
		want bool
	}{
		{"# title", true},
		{"#\ttitle", true},
		{"# \xff", true},
		{"#", false},
		{"#  ", false},
		{"# \u00a0\u2003", false},
		{"#\u00a0title", false},
		{" # title", false},
		{"## title", false},
	}
	prefixOnlyFailures, unicodeSeparatorFailures := 0, 0
	for _, fixture := range fixtures {
		if got := isHeading(fixture.line); got != fixture.want {
			t.Fatalf("isHeading(%q) = %t, want %t", fixture.line, got, fixture.want)
		}
		marker := strings.HasPrefix(fixture.line, "# ") || strings.HasPrefix(fixture.line, "#\t")
		if marker != fixture.want {
			prefixOnlyFailures++
		}
		rest, marked := strings.CutPrefix(fixture.line, "#")
		first, _ := utf8.DecodeRuneInString(rest)
		anySpace := marked && unicode.IsSpace(first) && strings.TrimSpace(rest) != ""
		if anySpace != fixture.want {
			unicodeSeparatorFailures++
		}
	}
	if prefixOnlyFailures != 2 || unicodeSeparatorFailures != 1 {
		t.Fatalf("mutant failures: prefix-only=%d, Unicode separator=%d, want 2 and 1",
			prefixOnlyFailures, unicodeSeparatorFailures)
	}
}
