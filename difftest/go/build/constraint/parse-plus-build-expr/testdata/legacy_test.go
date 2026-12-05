package constraint

import (
	"encoding/gob"
	"fmt"
	"os"
	"strings"
	"testing"
)

func encodeGoLeanLegacy(t *testing.T, x Expr, out []int) []int {
	t.Helper()
	switch x := x.(type) {
	case *TagExpr:
		for _, b := range []byte(x.Tag) {
			out = append(out, int(b))
		}
		return append(out, -4)
	case *NotExpr:
		return append(encodeGoLeanLegacy(t, x.X, out), -1)
	case *AndExpr:
		return append(encodeGoLeanLegacy(t, x.Y, encodeGoLeanLegacy(t, x.X, out)), -2)
	case *OrExpr:
		return append(encodeGoLeanLegacy(t, x.Y, encodeGoLeanLegacy(t, x.X, out)), -3)
	default:
		t.Fatalf("unexpected expression %T", x)
		return nil
	}
}

func TestGoLeanLegacyConstraint(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_LEGACY_CONSTRAINT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct{ Input, Want string }
	if err := gob.NewDecoder(file).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		expr, err := parsePlusBuildExpr(c.Input)
		literals := 0
		for clause := range strings.FieldsSeq(c.Input) {
			literals += 1 + strings.Count(clause, ",")
		}
		if literals > 101 {
			if expr != nil || err != errComplex || c.Want != "complex" {
				t.Fatalf("input %q: expected complexity error in Go and Lean, got %v, %v, %q", c.Input, expr, err, c.Want)
			}
			continue
		}
		if err != nil {
			t.Fatalf("input %q: %v", c.Input, err)
		}
		got := strings.Trim(fmt.Sprint(encodeGoLeanLegacy(t, expr, nil)), "[]")
		if got != c.Want {
			t.Fatalf("input %q: Go %q, Lean %q", c.Input, got, c.Want)
		}
		if literals == 0 && got != "105 103 110 111 114 101 -4" {
			t.Fatalf("input %q: expected ignore tag, got %q", c.Input, got)
		}
	}
}
