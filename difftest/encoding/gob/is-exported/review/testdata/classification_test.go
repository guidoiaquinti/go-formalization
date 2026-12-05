package gob

import "testing"

func TestGoLeanIsExportedReview(t *testing.T) {
	cases := []struct {
		name string
		want bool
	}{
		{"", false}, {"Z\xff", true}, {"[Z", false},
		{"É\x00", true}, {"éZ", false},
		{"\u01c4", true}, {"\u01c5Z", false}, {"\u01c6Z", false},
		{"\u212a\xff", true}, {"\u2160Z", false},
		{"\U00010400", true}, {"\U00010428Z", false},
		{"\xc3Z", false}, {"\xed\xa0\x80Z", false}, {"\uFFFDZ", false},
	}
	for _, c := range cases {
		if got := isExported(c.name); got != c.want {
			t.Fatalf("isExported(%q) = %t, want %t", c.name, got, c.want)
		}
	}
	t.Logf("%d independent literal first-rune classifications passed", len(cases))
}
