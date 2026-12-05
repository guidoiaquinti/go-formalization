package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var pkg = types.NewPackage("test/missing", "fixture")
var names = [2]string{"A", "Z"}

func method(name string, tag int, recv types.Type) *types.Func {
	res := types.Typ[types.Int]
	if tag == 2 {
		res = types.Typ[types.String]
	}
	var receiver *types.Var
	if recv != nil {
		receiver = types.NewVar(token.NoPos, pkg, "", recv)
	}
	sig := types.NewSignatureType(receiver, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", res)), false)
	return types.NewFunc(token.NoPos, pkg, name, sig)
}

func iface(tags [2]int) *types.Interface {
	var methods []*types.Func
	for i := len(tags) - 1; i >= 0; i-- {
		if tags[i] != 0 {
			methods = append(methods, method(names[i], tags[i], nil))
		}
	}
	return types.NewInterfaceType(methods, nil).Complete()
}

func concrete(tags [2]int, pointer bool) types.Type {
	var fields []*types.Var
	for i, tag := range tags {
		switch tag {
		case 4:
			fields = append(fields, types.NewField(token.NoPos, pkg, names[i], types.Typ[types.Int], false))
		case 5:
			for side := range 2 {
				name := fmt.Sprintf("Child%d_%d", i, side)
				child := types.NewNamed(types.NewTypeName(token.NoPos, pkg, name, nil), types.NewStruct(nil, nil), nil)
				child.AddMethod(method(names[i], 1, child))
				fields = append(fields, types.NewField(token.NoPos, pkg, name, child, true))
			}
		}
	}
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Source", nil), types.NewStruct(fields, nil), nil)
	ptr := types.NewPointer(named)
	for i, tag := range tags {
		switch tag {
		case 1, 2:
			named.AddMethod(method(names[i], tag, named))
		case 3:
			named.AddMethod(method(names[i], 1, ptr))
		}
	}
	if pointer {
		return ptr
	}
	return named
}

func expected(kind int, static bool, required, offered [2]int) (int, bool) {
	for i, req := range required {
		got := offered[i]
		switch {
		case req == 0, req == got, kind == 0 && !static && got == 0:
			continue
		case got == 3 && kind == 2:
			if req == 1 {
				continue
			}
			return i + 1, true
		default:
			return i + 1, got >= 1 && got <= 3
		}
	}
	return 0, false
}

func main() {
	var input strings.Builder
	var rows, wants []string
	for kind := range 3 {
		limit := 6
		if kind == 0 {
			limit = 3
		}
		for gotA := range limit {
			for gotZ := range limit {
				offered := [2]int{gotA, gotZ}
				var source types.Type
				if kind == 0 {
					source = iface(offered)
				} else {
					source = concrete(offered, kind == 2)
				}
				for reqA := range 3 {
					for reqZ := range 3 {
						required := [2]int{reqA, reqZ}
						target := iface(required)
						for static := range 2 {
							row := fmt.Sprintf("%d %d %d %d %d %d", kind, static, reqA, reqZ, gotA, gotZ)
							id, wrong := expected(kind, static == 1, required, offered)
							var want *types.Func
							if id > 0 {
								for i := 0; i < target.NumMethods(); i++ {
									if candidate := target.Method(i); candidate.Name() == names[id-1] {
										want = candidate
									}
								}
							}
							if method, gotWrong := types.MissingMethod(source, target, static == 1); method != want || gotWrong != wrong {
								log.Fatalf("case [%s]: got (%v, %t), want (%v, %t)", row, method, gotWrong, want, wrong)
							}
							fmt.Fprintln(&input, row)
							rows = append(rows, row)
							wants = append(wants, fmt.Sprintf("%d %t", id, wrong))
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-missing-method", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic MissingMethod profiles agreed in Go and Lean\n", len(rows))
}
