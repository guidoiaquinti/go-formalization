package comment

import (
	"encoding/json"
	"os"
	"testing"
)

func TestGoLeanIdentifier(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_DOC_IDENTIFIER_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Bytes []byte
		Size  int
		Name  bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		text := string(c.Bytes)
		if got, ok := ident(text); got != text[:c.Size] || ok != (c.Size != 0) {
			t.Fatalf("ident(%q) = (%q, %t), want (%q, %t)", text, got, ok, text[:c.Size], c.Size != 0)
		}
		if got := isName(text); got != c.Name {
			t.Fatalf("isName(%q) = %t, want %t", text, got, c.Name)
		}
	}
}
