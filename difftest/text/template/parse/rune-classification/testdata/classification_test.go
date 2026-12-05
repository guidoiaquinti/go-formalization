package parse

import (
	"bufio"
	"fmt"
	"os"
	"testing"
)

func TestGoLeanRuneClassification(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_TEMPLATE_PARSE_RUNES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		var r rune
		var space, alphaNumeric bool
		if n, err := fmt.Sscan(scanner.Text(), &r, &space, &alphaNumeric); n != 3 || err != nil {
			t.Fatalf("invalid rune classification row %q: %v", scanner.Text(), err)
		}
		if got := isSpace(r); got != space {
			t.Fatalf("isSpace(%d) = %t, want %t", r, got, space)
		}
		if got := isAlphaNumeric(r); got != alphaNumeric {
			t.Fatalf("isAlphaNumeric(%d) = %t, want %t", r, got, alphaNumeric)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
