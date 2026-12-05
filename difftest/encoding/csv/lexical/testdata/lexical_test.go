package csv

import (
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanCSVLexical(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CSV_LEXICAL_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Field []byte
		Comma rune
		Want  string
	}
	if err := json.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, tc := range cases {
		w := Writer{Comma: tc.Comma}
		got := fmt.Sprintf("%t|%d|%d|%t", validDelim(tc.Comma), lengthNL(tc.Field), nextRune(tc.Field), w.fieldNeedsQuotes(string(tc.Field)))
		if got != tc.Want {
			t.Fatalf("case %d delimiter %U bytes %x: got %q, want %q", i, tc.Comma, tc.Field, got, tc.Want)
		}
	}
}
