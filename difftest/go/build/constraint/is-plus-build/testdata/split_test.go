package constraint

import (
	"encoding/gob"
	"os"
	"testing"
)

func TestGoLeanSplitPlusBuild(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PLUS_BUILD_DIRECTIVES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []struct {
		Line, Expr string
		OK         bool
	}
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 51216 {
		t.Fatalf("got %d cases, want 51216", len(cases))
	}
	for i, c := range cases {
		expr, ok := splitPlusBuild(c.Line)
		if expr != c.Expr || ok != c.OK {
			t.Fatalf("row %d line %q: got %q, %t, want %q, %t", i, c.Line, expr, ok, c.Expr, c.OK)
		}
	}
}
