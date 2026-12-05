package constraint

import (
	"encoding/gob"
	"fmt"
	"os"
	"testing"
)

func callGoLeanAtom(p *exprParser) (result Expr, raised any) {
	defer func() { raised = recover() }()
	return p.atom(), nil
}

func TestGoLeanConstraintAtom(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTRAINT_ATOM_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct{ Input, Want, Lookahead string }
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		p := &exprParser{s: c.Input}
		p.lex()
		expr, raised := callGoLeanAtom(p)
		var got string
		switch e := raised.(type) {
		case nil:
			tag, ok := expr.(*TagExpr)
			if !ok || tag == nil || p.tok != c.Lookahead || p.isTag || p.i != len(c.Input) {
				t.Fatalf("input %q: got %T, lookahead %q, cursor %d", c.Input, expr, p.tok, p.i)
			}
			got = "ok " + tag.Tag
		case *SyntaxError:
			got = fmt.Sprintf("error %d %s", e.Offset, e.Err)
		default:
			t.Fatalf("input %q: unexpected panic %v", c.Input, raised)
		}
		if got != c.Want {
			t.Fatalf("input %q: Go %q, Lean %q", c.Input, got, c.Want)
		}
	}
}
