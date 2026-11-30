package ir

import (
	"cmd/compile/internal/types"
	"testing"
)

func TestGoLeanIRSharedSymbolControl(t *testing.T) {
	first, second := &types.Sym{Name: "equal"}, &types.Sym{Name: "equal"}
	name := &Name{sym: first, Offset_: 48, Class: PPARAM}
	fn := &Func{Nname: name}
	field := &types.Field{Sym: first}
	selector, key := &SelectorExpr{Sel: second, Selection: field}, &StructKeyExpr{Field: field}
	for _, symbol := range []*types.Sym{second, nil, first} {
		name.SetSym(symbol)
		if name.Sym() != symbol || fn.Sym() != symbol || name.Offset_ != 48 || name.Class != PPARAM {
			t.Fatal("shared Name update did not preserve exact identity and unrelated fields")
		}
	}
	field.Sym = nil
	if selector.Sym() != second || key.Sym() != nil {
		t.Fatal("selector and key followed the wrong symbol field")
	}
}
