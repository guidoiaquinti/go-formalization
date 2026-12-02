package jsontext

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanReorderObjects(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REORDER_OBJECTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct{ Input, Expected string }
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2560 {
		t.Fatalf("got %d cases, want 2560", len(rows))
	}
	for i, row := range rows {
		b := []byte(row.Input)
		mustReorderObjects(b)
		if string(b) != row.Expected {
			t.Fatalf("row %d input %q: got %q, want %q", i, row.Input, b, row.Expected)
		}
		mustReorderObjects(b)
		if string(b) != row.Expected {
			t.Fatalf("row %d input %q: second call changed bytes to %q", i, row.Input, b)
		}
	}
	t.Logf("%d mustReorderObjects cases passed", len(rows))
}
