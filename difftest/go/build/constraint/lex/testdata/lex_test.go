package constraint

import (
	"encoding/gob"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode/utf8"
)

func callGoLeanLex(p *exprParser) (raised any) {
	defer func() { raised = recover() }()
	p.lex()
	return nil
}

func TestGoLeanConstraintLex(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_CONSTRAINT_LEX_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Input  string
		Offset int
		Want   string
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		p := &exprParser{s: c.Input, i: c.Offset, pos: -1, tok: "previous", isTag: true, size: 23}
		raised := callGoLeanLex(p)
		var got string
		switch e := raised.(type) {
		case nil:
			if p.pos < c.Offset || p.i < p.pos || p.i > len(c.Input) || p.tok != c.Input[p.pos:p.i] {
				t.Fatalf("input %q at %d: inconsistent token and offsets: %+v", c.Input, c.Offset, p)
			}
			got = fmt.Sprintf("token %d %d %t", p.pos, len(p.tok), p.isTag)
		case *SyntaxError:
			r, _ := utf8.DecodeRuneInString(c.Input[p.i:])
			if p.i != e.Offset || p.tok != "previous" || p.pos != -1 || p.isTag ||
				e.Err != "invalid syntax at "+string(r) {
				t.Fatalf("input %q at %d: inconsistent error or state: %+v, %+v", c.Input, c.Offset, p, e)
			}
			got = fmt.Sprintf("invalid %d %d", e.Offset, r)
		default:
			t.Fatalf("input %q at %d: unexpected panic %v", c.Input, c.Offset, raised)
		}
		skipped := len(c.Input[c.Offset:]) - len(strings.TrimLeft(c.Input[c.Offset:], " \t"))
		if got != c.Want || p.size != 23 || !strings.HasPrefix(got, fmt.Sprintf("token %d ", c.Offset+skipped)) &&
			!strings.HasPrefix(got, fmt.Sprintf("invalid %d ", c.Offset+skipped)) {
			t.Fatalf("input %q at %d: Go %q, Lean %q", c.Input, c.Offset, got, c.Want)
		}
	}
}
