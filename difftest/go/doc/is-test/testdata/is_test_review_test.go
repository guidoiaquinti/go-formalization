package doc

import (
	"strings"
	"testing"
)

func TestGoLeanDocIsTestReview(t *testing.T) {
	asciiFailures := 0
	for _, test := range []struct {
		name, prefix string
		want         bool
	}{
		{"Test", "Test", true},
		{"Testabc", "Test", false},
		{"Testé", "Test", false},
		{"Test𐐨", "Test", false},
		{"Test𐐀", "Test", true},
		{"Testǅ", "Test", true},
		{"Test\xff", "Test", true},
		{"\xc3\xa9", "\xc3", true},
		{"NotTest", "Test", false},
		{"", "", true},
	} {
		if got := isTest(test.name, test.prefix); got != test.want {
			t.Fatalf("isTest(%q, %q) = %t, want %t", test.name, test.prefix, got, test.want)
		}
		tail, found := strings.CutPrefix(test.name, test.prefix)
		ascii := found && (tail == "" || tail[0] < 'a' || tail[0] > 'z')
		if ascii != test.want {
			asciiFailures++
		}
	}
	if asciiFailures != 2 {
		t.Fatalf("ASCII-only classification disagreed on %d fixtures, want 2", asciiFailures)
	}
}
