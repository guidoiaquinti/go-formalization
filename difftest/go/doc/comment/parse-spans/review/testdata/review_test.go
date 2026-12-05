package comment

import (
	"slices"
	"testing"
)

func TestGoLeanParseSpansReview(t *testing.T) {
	for _, test := range []struct {
		name  string
		lines []string
		want  []span
	}{
		{"empty", []string{"", ""}, nil},
		{"retry and brace", []string{"", "func f() {", "\tfmt.Println()", "}", "paragraph"}, []span{
			{1, 4, spanCode}, {4, 5, spanPara},
		}},
		{"indented list", []string{"\t- First", "", "\t- Second", "", "paragraph"}, []span{
			{0, 3, spanList}, {4, 5, spanPara},
		}},
		{"heading and later code", []string{"# Heading", "", "\tx"}, []span{
			{0, 1, spanHeading}, {2, 3, spanCode},
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := parseSpans(test.lines)
			if !slices.Equal(got, test.want) || (got == nil) != (test.want == nil) {
				t.Fatalf("spans = %v, want %v", got, test.want)
			}
		})
	}
}
