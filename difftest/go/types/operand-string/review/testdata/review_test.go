package types

import (
	"go/ast"
	"testing"
)

func TestGoLeanReviewOperandString(t *testing.T) {
	fixtures := []struct {
		operand operand
		want    string
	}{
		{operand{mode_: value, typ_: Typ[Invalid]}, "value with invalid type"},
		{operand{mode_: variable, typ_: Typ[Invalid], expr: ast.NewIdent("bad")}, "bad (variable with invalid type)"},
		{operand{mode_: typexpr, typ_: NewSlice(Typ[Int])}, "[]int (type)"},
	}
	for i, fixture := range fixtures {
		if got := fixture.operand.String(); got != fixture.want {
			t.Fatalf("operand control %d: got %q, want %q", i+1, got, fixture.want)
		}
	}
}
