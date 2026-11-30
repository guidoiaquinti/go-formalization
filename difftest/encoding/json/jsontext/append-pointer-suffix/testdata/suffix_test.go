package jsontext

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanAppendPointerSuffix(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_POINTER_SUFFIX"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct{ Prefix, Reversed, Want string }
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60018 {
		t.Fatalf("got %d rows", len(rows))
	}
	for i, r := range rows {
		e := pointerSuffixError{reversePointer: []byte(r.Reversed)}
		prefix := []byte(r.Prefix)
		if got := string(e.appendPointer(prefix)); got != r.Want {
			t.Fatalf("row %d: appendPointer(%q, %q) = %q, want %q", i, r.Prefix, r.Reversed, got, r.Want)
		}
		if string(e.reversePointer) != r.Reversed {
			t.Fatalf("row %d: reversed suffix changed", i)
		}
	}
	t.Logf("%d cases passed", len(rows))
}
