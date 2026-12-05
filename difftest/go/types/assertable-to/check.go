package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var owner = types.NewPackage("test/source", "source")
var other = types.NewPackage("test/foreign", "foreign")

// Tags 1 and 2 have different result types. Tags 3 and 4 use the same
// result types but add the method to the pointer receiver only.
func method(pkg *types.Package, name string, tag int, receiver types.Type) *types.Func {
	result := types.Typ[types.Int]
	if tag == 2 || tag == 4 {
		result = types.Typ[types.String]
	}
	var recv *types.Var
	if receiver != nil {
		recv = types.NewVar(token.NoPos, pkg, "", receiver)
	}
	sig := types.NewSignatureType(recv, nil, nil, nil,
		types.NewTuple(types.NewVar(token.NoPos, nil, "", result)), false)
	return types.NewFunc(token.NoPos, pkg, name, sig)
}

func source(exported, hidden int) *types.Interface {
	var methods []*types.Func
	if exported != 0 {
		methods = append(methods, method(owner, "M", exported, nil))
	}
	if hidden != 0 {
		methods = append(methods, method(owner, "m", hidden, nil))
	}
	return types.NewInterfaceType(methods, nil).Complete()
}

func targets(exported, hidden, pkgTag int) (types.Type, types.Type) {
	pkg := owner
	if pkgTag == 1 {
		pkg = other
	}
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "T", nil), types.NewStruct(nil, nil), nil)
	ptr := types.NewPointer(named)
	for _, entry := range []struct {
		name string
		tag  int
	}{{"M", exported}, {"m", hidden}} {
		if entry.tag != 0 {
			var receiver types.Type = named
			if entry.tag >= 3 {
				receiver = ptr
			}
			named.AddMethod(method(pkg, entry.name, entry.tag, receiver))
		}
	}
	return named, ptr
}

func compatible(required, offered int, pointer bool) bool {
	return required == 0 || offered == required || pointer && offered == required+2
}

func main() {
	var input strings.Builder
	var rows, expected []string
	appendCase := func(v *types.Interface, t types.Type, want bool, reqM, reqHidden, gotM, gotHidden, foreign, mode int) {
		row := fmt.Sprintf("%d %d %d %d %d %d", reqM, reqHidden, gotM, gotHidden, foreign, mode)
		if got := types.AssertableTo(v, t); got != want {
			log.Fatalf("case [%s]: Go returned %t, want %t", row, got, want)
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		expected = append(expected, strconv.FormatBool(want))
	}
	for reqM := range 3 {
		for reqHidden := range 3 {
			v := source(reqM, reqHidden)
			targetInterface := source(2, 1)
			namedInterface := types.NewNamed(types.NewTypeName(token.NoPos, other, "I", nil), targetInterface, nil)
			appendCase(v, types.Typ[types.Invalid], false, reqM, reqHidden, 0, 0, 0, 0)
			appendCase(v, targetInterface, true, reqM, reqHidden, 0, 0, 0, 1)
			appendCase(v, namedInterface, true, reqM, reqHidden, 0, 0, 0, 4)
			for gotM := range 5 {
				for gotHidden := range 5 {
					for foreign := range 2 {
						named, pointer := targets(gotM, gotHidden, foreign)
						for i, t := range []types.Type{named, pointer} {
							want := compatible(reqM, gotM, i == 1) &&
								(reqHidden == 0 || foreign == 0 && compatible(reqHidden, gotHidden, i == 1))
							appendCase(v, t, want, reqM, reqHidden, gotM, gotHidden, foreign, i+2)
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-assertable-to", len(rows), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d AssertableTo cases agreed in Go and Lean\n", len(rows))
}
