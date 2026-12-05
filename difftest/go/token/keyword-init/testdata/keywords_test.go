package token

import "testing"

func TestGoLeanKeywordInit(t *testing.T) {
	words := []string{"break", "case", "chan", "const", "continue", "default", "defer", "else", "fallthrough",
		"for", "func", "go", "goto", "if", "import", "interface", "map", "package", "range", "return",
		"select", "struct", "switch", "type", "var"}
	if len(keywords) != len(words) {
		t.Fatalf("initialized map has %d entries, want %d", len(keywords), len(words))
	}
	for i, word := range words {
		if got := keywords[word]; got != Token(61+i) {
			t.Fatalf("keyword %q has token %d, want %d", word, got, 61+i)
		}
	}
}
