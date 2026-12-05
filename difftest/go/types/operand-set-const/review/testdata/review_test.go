package types

import (
	"go/ast"
	"go/constant"
	"go/token"
	"testing"
)

func TestGoLeanReviewOperandSetConst(t *testing.T) {
	expr := ast.NewIdent("retained")
	previous := constant.MakeString("old")
	x := operand{mode_: value, typ_: Typ[String], val: previous, expr: expr}
	x.setConst(token.FLOAT, "1e")
	if x.mode_ != invalid || x.typ_ != Typ[Invalid] || x.val != previous || x.expr != expr {
		t.Fatal("invalid float did not preserve the old value and expression")
	}

	x.setConst(token.CHAR, "'λ'")
	value, exact := constant.Int64Val(x.val)
	if x.mode_ != constant_ || x.typ_ != Typ[UntypedRune] || !exact || value != 'λ' || x.expr != expr {
		t.Fatal("valid character did not set the canonical rune type and exact value")
	}
	want := x.val
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("unsupported token did not panic")
			}
		}()
		x.setConst(token.IDENT, "name")
	}()
	if x.mode_ != constant_ || x.typ_ != Typ[UntypedRune] || x.val != want || x.expr != expr {
		t.Fatal("unsupported token changed the operand before panicking")
	}
}
