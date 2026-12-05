package types

import (
	"go/token"
	"internal/types/errors"
	"testing"
)

func TestGoLeanCycleErrorReview(t *testing.T) {
	fset := token.NewFileSet()
	file := fset.AddFile("review.go", 1, 50)
	pkg := NewPackage("example.org/check", "check")
	a := NewTypeName(file.Pos(1), pkg, "A", nil)
	NewAlias(a, Typ[Bool])
	b := NewVar(file.Pos(9), pkg, "B", Typ[Int])
	c := NewTypeName(file.Pos(5), pkg, "C", nil)
	NewAlias(c, Typ[String])
	cycle := []Object{a, b, c}
	cases := []struct {
		start     int
		objects   []Object
		want      []string
		positions []token.Pos
		cRHS      Type
	}{
		{1, cycle, []string{"invalid cycle in declaration of B", "\tB refers to C", "\tC refers to A", "\tA refers to B"}, []token.Pos{10, 10, 6, 2}, Typ[String]},
		{2, cycle, []string{"invalid recursive type C", "\tC refers to A", "\tA refers to B", "\tB refers to C"}, []token.Pos{6, 6, 2, 10}, Typ[Invalid]},
		{0, []Object{c}, []string{"invalid recursive type: C refers to itself"}, []token.Pos{6}, Typ[Invalid]},
		{0, []Object{b}, []string{"invalid cycle in declaration: B refers to itself"}, []token.Pos{10}, Typ[String]},
	}
	for i, cse := range cases {
		c.Type().(*Alias).fromRHS = Typ[String]
		seen := 0
		check := NewChecker(&Config{Error: func(err error) {
			e := err.(Error)
			if seen >= len(cse.want) || e.Msg != cse.want[seen] || e.Pos != cse.positions[seen] ||
				e.go116code != errors.InvalidDeclCycle || e.Soft || e.Fset != fset {
				t.Fatalf("case %d diagnostic %d: %+v", i, seen, e)
			}
			if a.Type().(*Alias).Rhs() != Typ[Bool] || c.Type().(*Alias).Rhs() != cse.cRHS {
				t.Fatalf("case %d alias RHS state during report", i)
			}
			seen++
		}}, fset, pkg, nil)
		check.cycleError(cse.objects, cse.start)
		if seen != len(cse.want) {
			t.Fatalf("case %d produced %d diagnostics, want %d", i, seen, len(cse.want))
		}
	}
}
