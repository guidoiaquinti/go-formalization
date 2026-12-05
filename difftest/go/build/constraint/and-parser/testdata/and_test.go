package constraint

import (
	"encoding/gob"
	"fmt"
	"os"
	"strings"
	"testing"
)

func callGoLeanParseAnd(p *exprParser, disjunction bool) (result Expr, raised any) {
	defer func() { raised = recover() }()
	if disjunction {
		return p.or(), nil
	}
	return p.and(), nil
}

func renderGoLeanChain(t *testing.T, expr Expr) string {
	t.Helper()
	switch x := expr.(type) {
	case *TagExpr:
		return x.Tag
	case *AndExpr:
		return "(" + renderGoLeanChain(t, x.X) + "&&" + renderGoLeanChain(t, x.Y) + ")"
	case *OrExpr:
		return "(" + renderGoLeanChain(t, x.X) + "||" + renderGoLeanChain(t, x.Y) + ")"
	default:
		t.Fatalf("unexpected expression %T", expr)
		return ""
	}
}

func TestGoLeanParseAnd(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTRAINT_PARSE_AND_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Input, Want, Lookahead string
		Disjunction            bool
		WantParseExpr          string
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		p := &exprParser{s: c.Input}
		expr, raised := callGoLeanParseAnd(p, c.Disjunction)
		var got string
		switch e := raised.(type) {
		case nil:
			if p.tok != c.Lookahead || p.i != len(c.Input) ||
				p.pos != len(c.Input)-len(c.Lookahead) || p.isTag != (c.Lookahead == "a0") {
				t.Fatalf("input %q: incorrect lookahead %+v", c.Input, p)
			}
			got = renderGoLeanChain(t, expr)
		case *SyntaxError:
			got = fmt.Sprintf("error %d %s", e.Offset, e.Err)
		default:
			t.Fatalf("input %q: unexpected panic %v", c.Input, raised)
		}
		if got != c.Want {
			t.Fatalf("input %q: Go %q, Lean %q", c.Input, got, c.Want)
		}
		if c.Disjunction {
			parsed, err := parseExpr(c.Input)
			rendered := "-"
			if parsed != nil {
				rendered = renderGoLeanChain(t, parsed)
			}
			status := "ok"
			if err != nil {
				parseErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("input %q: unexpected error %T", c.Input, err)
				}
				status = fmt.Sprintf("error %d %s", parseErr.Offset, parseErr.Err)
			}
			if got := strings.Join([]string{rendered, status}, "|"); got != c.WantParseExpr {
				t.Fatalf("input %q: parseExpr got %q, Lean %q", c.Input, got, c.WantParseExpr)
			}
		}
	}
}
