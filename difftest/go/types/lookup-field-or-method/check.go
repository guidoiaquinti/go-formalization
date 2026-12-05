package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var owner = types.NewPackage("test/lookup", "fixture")
var foreign = types.NewPackage("test/foreign", "foreign")
var integer = types.Typ[types.Int]

func field(name string, typ types.Type, embedded bool) *types.Var {
	return types.NewField(token.NoPos, owner, name, typ, embedded)
}

func named(name string, underlying types.Type) *types.Named {
	return types.NewNamed(types.NewTypeName(token.NoPos, owner, name, nil), underlying, nil)
}

func makeType(root, left, right, pointer int) types.Type {
	var fields []*types.Var
	for i, mode := range []int{left, right} {
		name := fmt.Sprintf("Leaf%d", i)
		var typ types.Type = integer
		if mode != 0 {
			leaf := named(name, types.NewStruct([]*types.Var{field("x", integer, false)}, nil))
			ptr := types.NewPointer(leaf)
			recv := types.NewVar(token.NoPos, owner, "recv", ptr)
			sig := types.NewSignatureType(recv, nil, nil, nil, nil, false)
			leaf.AddMethod(types.NewFunc(token.NoPos, owner, "M", sig))
			typ = leaf
			if mode == 2 {
				typ = ptr
			}
		}
		fields = append(fields, field(name, typ, mode != 0))
	}
	if root == 1 {
		fields = append(fields, field("M", integer, false))
	}
	fields = append(fields, field("_", integer, false))
	base := named("Root", types.NewStruct(fields, nil))
	switch pointer {
	case 1:
		return types.NewPointer(base)
	case 2:
		return named("Pointer", types.NewPointer(base))
	default:
		return base
	}
}

func expected(root, left, right, pointer int, addressable bool, query int) string {
	switch {
	case query >= 2:
		return "missing"
	case query == 0 && root == 1:
		return fmt.Sprintf("field:2:%t", pointer != 0)
	case left == 0 && right == 0:
		return "missing"
	case left != 0 && right != 0:
		return "ambiguous:1,0"
	}
	index, mode := 0, left
	if left == 0 {
		index, mode = 1, right
	}
	indirect := pointer != 0 || mode == 2
	if query == 1 {
		return fmt.Sprintf("field:%d,0:%t", index, indirect)
	}
	if pointer == 2 {
		return "missing"
	}
	if !indirect && !addressable {
		return "unavailable"
	}
	return fmt.Sprintf("method:%d,0:%t", index, indirect)
}

func actual(typ types.Type, addressable bool, query int, wantSelection bool) string {
	pkg := owner
	if query == 2 {
		pkg = foreign
	}
	name := []string{"M", "x", "x", "_"}[query]
	obj, index, indirect := types.LookupFieldOrMethod(typ, addressable, pkg, name)
	selection, ok := types.LookupSelection(typ, addressable, pkg, name)
	if ok != wantSelection {
		log.Fatalf("%s.%s: LookupSelection success=%t, want %t", typ, name, ok, wantSelection)
	}
	if ok {
		kind := types.FieldVal
		if _, method := obj.(*types.Func); method {
			kind = types.MethodVal
		}
		if selection.Obj() != obj || selection.Recv() != typ || selection.Kind() != kind ||
			!slices.Equal(selection.Index(), index) || selection.Indirect() != indirect {
			log.Fatalf("%s.%s: LookupSelection did not preserve the object, receiver, kind, path or indirect flag", typ, name)
		}
	} else if selection.Obj() != nil || selection.Recv() != nil ||
		selection.Index() != nil || selection.Indirect() || selection.Kind() != types.FieldVal {
		log.Fatalf("%s.%s: unsuccessful LookupSelection returned a nonzero selection", typ, name)
	}
	parts := make([]string, len(index))
	for i, n := range index {
		parts[i] = fmt.Sprint(n)
	}
	path := strings.Join(parts, ",")
	switch obj.(type) {
	case *types.Func:
		return fmt.Sprintf("method:%s:%t", path, indirect)
	case *types.Var:
		return fmt.Sprintf("field:%s:%t", path, indirect)
	case nil:
		switch {
		case index != nil && !indirect:
			return "ambiguous:" + path
		case index == nil && indirect:
			return "unavailable"
		case index == nil:
			return "missing"
		}
	}
	log.Fatalf("unexpected object or failure state: %v, %v, %t", obj, index, indirect)
	return ""
}

func main() {
	var input strings.Builder
	var rows, wants []string
	for root := range 2 {
		for left := range 3 {
			for right := range 3 {
				for pointer := range 3 {
					typ := makeType(root, left, right, pointer)
					for address := range 2 {
						for query := range 4 {
							row := fmt.Sprintf("%d %d %d %d %d %d", root, left, right, pointer, address, query)
							want := expected(root, left, right, pointer, address != 0, query)
							wantSelection := strings.HasPrefix(want, "method:") || strings.HasPrefix(want, "field:")
							if got := actual(typ, address != 0, query, wantSelection); got != want {
								log.Fatalf("case [%s]: Go returned %q, want %q", row, got, want)
							}
							fmt.Fprintln(&input, row)
							rows = append(rows, row)
							selected := "none"
							if wantSelection {
								selected = fmt.Sprintf("%d:%s", pointer, want)
							}
							wants = append(wants, want+" | "+selected)
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-lookup-field-or-method", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic LookupFieldOrMethod and LookupSelection profiles agreed in Go and Lean\n", len(rows))
}
