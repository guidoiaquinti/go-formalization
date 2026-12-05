package comment

import (
	"strings"
	"testing"
)

func TestGoLeanReviewIsScheme(t *testing.T) {
	foldedFailures, genericFailures := 0, 0
	for _, test := range []struct {
		input string
		want  bool
	}{
		{"file", true}, {"ftp", true}, {"gopher", true}, {"http", true},
		{"https", true}, {"mailto", true}, {"nntp", true},
		{"HTTP", false}, {"Ftp", false}, {"ssh", false}, {"webcal", false},
		{"http:", false}, {"http\x00", false}, {"", false},
	} {
		if got := isScheme(test.input); got != test.want {
			t.Errorf("isScheme(%q) = %t, want %t", test.input, got, test.want)
		}
		if isScheme(strings.ToLower(test.input)) != test.want {
			foldedFailures++
		}
		lettersOnly := test.input != "" && !strings.ContainsFunc(test.input, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
		})
		if lettersOnly != test.want {
			genericFailures++
		}
	}
	if foldedFailures != 2 || genericFailures != 4 {
		t.Fatalf("case-folded failures=%d, letters-only failures=%d, want 2 and 4", foldedFailures, genericFailures)
	}
}
