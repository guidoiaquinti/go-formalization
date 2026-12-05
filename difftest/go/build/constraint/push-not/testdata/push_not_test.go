package constraint

import (
	"encoding/gob"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func decodeGoLeanBoolExpr(tokens []int) Expr {
	var stack []Expr
	for _, token := range tokens {
		n := len(stack)
		switch token {
		case -1:
			stack[n-1] = &NotExpr{X: stack[n-1]}
		case -2:
			stack = append(stack[:n-2], &AndExpr{X: stack[n-2], Y: stack[n-1]})
		case -3:
			stack = append(stack[:n-2], &OrExpr{X: stack[n-2], Y: stack[n-1]})
		default:
			stack = append(stack, &TagExpr{Tag: strconv.Itoa(token)})
		}
	}
	return stack[0]
}

func encodeGoLeanNegations(t *testing.T, expr Expr, out []int) []int {
	t.Helper()
	switch x := expr.(type) {
	case *TagExpr:
		token, err := strconv.Atoi(x.Tag)
		if err != nil {
			t.Fatal(err)
		}
		return append(out, token)
	case *NotExpr:
		if _, ok := x.X.(*TagExpr); !ok {
			t.Fatalf("unexpected negated node %T", x.X)
		}
		return append(encodeGoLeanNegations(t, x.X, out), -1)
	case *AndExpr:
		return append(encodeGoLeanNegations(t, x.Y, encodeGoLeanNegations(t, x.X, out)), -2)
	case *OrExpr:
		return append(encodeGoLeanNegations(t, x.Y, encodeGoLeanNegations(t, x.X, out)), -3)
	default:
		t.Fatalf("unexpected node %T", x)
		return nil
	}
}

func TestGoLeanPushNot(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_PUSH_NOT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Input, Output []int
		Negate        bool
		BuildLines    string
	}
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for row, c := range cases {
		input := decodeGoLeanBoolExpr(c.Input)
		got := pushNot(input, c.Negate)
		if tokens := encodeGoLeanNegations(t, got, nil); !slices.Equal(tokens, c.Output) {
			t.Fatalf("row %d: Go %v, Lean %v", row, tokens, c.Output)
		}
		lines, err := PlusBuildLines(input)
		if c.BuildLines == "complex" {
			if err != errComplex || lines != nil {
				t.Fatalf("row %d: expected complexity error, got %v, %v", row, lines, err)
			}
		} else if err != nil || strings.Join(lines, "|") != c.BuildLines {
			t.Fatalf("row %d: Go lines %q, err %v, Lean %q", row, lines, err, c.BuildLines)
		}
		var legacy []Expr
		for _, line := range lines {
			parsed, err := Parse(line)
			if err != nil {
				t.Fatalf("row %d: cannot parse generated line %q: %v", row, line, err)
			}
			legacy = append(legacy, parsed)
		}
		for bits := range 16 {
			value := func(tag string) bool { return bits&(1<<(tag[0]-'0')) != 0 }
			if got.Eval(value) != (input.Eval(value) != c.Negate) {
				t.Fatalf("row %d: assignment %04b changed the requested truth value", row, bits)
			}
			if err == nil {
				holds := true
				for _, parsed := range legacy {
					holds = holds && parsed.Eval(value)
				}
				if holds != input.Eval(value) {
					t.Fatalf("row %d: generated lines changed assignment %04b", row, bits)
				}
			}
		}
	}
}
