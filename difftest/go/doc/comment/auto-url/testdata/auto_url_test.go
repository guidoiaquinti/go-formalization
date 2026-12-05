package comment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanDocCommentAutoURL(t *testing.T) {
	var cases []struct {
		Input, Prefix string
		OK            bool
	}
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_COMMENT_AUTO_URL_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for i, test := range cases {
		got, ok := autoURL(test.Input)
		if got != test.Prefix || ok != test.OK {
			t.Fatalf("case %d %q: got %q, %t; want %q, %t", i, test.Input, got, ok, test.Prefix, test.OK)
		}
	}
	t.Logf("%d pinned autoURL cases", len(cases))
}
