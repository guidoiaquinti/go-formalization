package constraint

import (
	"encoding/gob"
	"fmt"
	"os"
	"testing"
)

func callGoLeanParseNot(p *exprParser) (result Expr, raised any) {
	defer func() { raised = recover() }()
	return p.not(), nil
}

func TestGoLeanParseNot(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTRAINT_PARSE_NOT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Input, Want, Lookahead string
		Size                   int
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		p := &exprParser{s: c.Input, pos: 17, size: c.Size, tok: "previous", isTag: true}
		expr, raised := callGoLeanParseNot(p)
		if p.size != c.Size+1 {
			t.Fatalf("input %q: size %d, want %d", c.Input, p.size, c.Size+1)
		}
		if c.Size >= 1000 && (p.i != 0 || p.pos != 17 || p.tok != "previous" || !p.isTag) {
			t.Fatalf("input %q: over-limit call advanced lexer: %+v", c.Input, p)
		}
		var got string
		switch e := raised.(type) {
		case nil:
			prefix := ""
			if negation, ok := expr.(*NotExpr); ok {
				expr = negation.X
				prefix = "!"
			}
			tag, ok := expr.(*TagExpr)
			if !ok || tag == nil || p.tok != c.Lookahead || p.isTag || p.i != len(c.Input) {
				t.Fatalf("input %q: got %T, lookahead %q, cursor %d", c.Input, expr, p.tok, p.i)
			}
			got = "ok " + prefix + tag.Tag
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
