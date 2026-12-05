package types

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanRecordBuiltinReview(t *testing.T) {
	fs := token.NewFileSet()
	root, err := parser.ParseExprFrom(fs, "builtin.go", "((unsafe.Add))", 0)
	if err != nil {
		t.Fatal(err)
	}
	inner := root.(*ast.ParenExpr).X
	selector := inner.(*ast.ParenExpr).X.(*ast.SelectorExpr)
	distinct := ast.NewIdent("Add")
	marker := TypeAndValue{mode: constant_, Type: Typ[Int], Value: constant.MakeInt64(17)}
	info := &Info{Types: map[ast.Expr]TypeAndValue{
		selector: marker, selector.X: marker, selector.Sel: marker, distinct: marker,
	}}
	pkg := NewPackage("probe/record-builtin", "probe")
	sig := NewSignatureType(nil, nil, nil, NewTuple(NewVar(token.NoPos, pkg, "n", Typ[Int])),
		NewTuple(NewVar(token.NoPos, pkg, "", Typ[Bool])), false)
	check := NewChecker(nil, fs, pkg, info)
	check.recordBuiltinType(root, sig)
	want := TypeAndValue{mode: builtin, Type: sig}
	for _, node := range []ast.Expr{root, inner, selector} {
		if got := info.Types[node]; got != want {
			t.Fatalf("record for %T = %+v, want %+v", node, got, want)
		}
	}
	for _, node := range []ast.Expr{selector.X, selector.Sel, distinct} {
		if got := info.Types[node]; got != marker {
			t.Fatalf("unrelated node %T changed: %+v", node, got)
		}
	}
	if len(info.Types) != 6 {
		t.Fatalf("recorded %d nodes, want six", len(info.Types))
	}

	disabled := &Info{}
	NewChecker(nil, fs, pkg, disabled).recordBuiltinType(root, sig)
	if disabled.Types != nil {
		t.Fatal("allocated a disabled Types map")
	}
	t.Log("Builtin recording preserved selector children, an unrelated node and the disabled map.")
}
