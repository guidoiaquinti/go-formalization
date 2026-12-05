package types

import (
	"go/ast"
	"go/constant"
	"go/token"
	"testing"
)

func TestGoLeanUpdateExprValueReview(t *testing.T) {
	first, second, missing := ast.NewIdent("X"), ast.NewIdent("X"), ast.NewIdent("X")
	original, change := constant.MakeInt64(17), constant.MakeInt64(23)
	published := TypeAndValue{mode: constant_, Type: Typ[Int], Value: original}
	check := NewChecker(nil, token.NewFileSet(), NewPackage("probe/cache", "cache"),
		&Info{Types: map[ast.Expr]TypeAndValue{first: published}})

	check.updateExprVal(first, change)
	if check.untyped != nil {
		t.Fatal("updating an absent expression allocated a cache")
	}
	firstEntry := exprInfo{mode: constant_, typ: Typ[UntypedInt], val: original, isLhs: true}
	secondEntry := exprInfo{mode: constant_, typ: Typ[UntypedInt], val: original}
	check.untyped = map[ast.Expr]exprInfo{first: firstEntry, second: secondEntry}
	check.updateExprVal(missing, change)
	if len(check.untyped) != 2 || check.untyped[first] != firstEntry || check.untyped[second] != secondEntry {
		t.Fatal("updating an absent same-spelling node changed a cached entry")
	}

	for _, replacement := range []constant.Value{change, nil} {
		check.updateExprVal(first, replacement)
		want := firstEntry
		want.val = replacement
		if got := check.untyped[first]; got != want {
			t.Fatalf("cached target = %+v, want %+v", got, want)
		}
		if check.untyped[second] != secondEntry || len(check.untyped) != 2 {
			t.Fatal("replaced a different same-spelling expression")
		}
		if check.Info.Types[first] != published || len(check.Info.Types) != 1 {
			t.Fatal("changed the published typed map")
		}
	}
	t.Log("Exact node, cache metadata, and published value remained independent.")
}
