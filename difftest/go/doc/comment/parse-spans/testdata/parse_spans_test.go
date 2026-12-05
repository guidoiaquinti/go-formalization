package comment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanDocCommentParseSpans(t *testing.T) {
	var cases []struct {
		Lines []string
		Want  []struct{ Start, Stop, Kind int }
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_PARSE_SPANS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		got := parseSpans(test.Lines)
		if len(got) != len(test.Want) || (got == nil) != (test.Want == nil) {
			t.Fatalf("case %d %q: got %v, want %v", i, test.Lines, got, test.Want)
		}
		for j, want := range test.Want {
			if got[j] != (span{want.Start, want.Stop, spanKind(want.Kind)}) {
				t.Fatalf("case %d %q span %d: got %v, want %+v", i, test.Lines, j, got[j], want)
			}
		}
	}
	t.Logf("%d pinned parseSpans cases", len(cases))
}
