package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var pkg = types.NewPackage("test/methodset", "fixture")
var integer = types.Typ[types.Int]

func named(name string, underlying types.Type) *types.Named {
	return types.NewNamed(types.NewTypeName(token.NoPos, pkg, name, nil), underlying, nil)
}

func method(name string, receiver types.Type) *types.Func {
	var recv *types.Var
	if receiver != nil {
		recv = types.NewVar(token.NoPos, pkg, "", receiver)
	}
	sig := types.NewSignatureType(recv, nil, nil, nil, nil, false)
	return types.NewFunc(token.NoPos, pkg, name, sig)
}

func entry(name int, path []int, indirect bool) string {
	parts := make([]string, len(path))
	for i, index := range path {
		parts[i] = fmt.Sprint(index)
	}
	return fmt.Sprintf("%d:%s:%t", name, strings.Join(parts, ","), indirect)
}

func render(entries []string) string {
	if len(entries) == 0 {
		return "empty"
	}
	return strings.Join(entries, ";")
}

func actual(typ types.Type) string {
	set := types.NewMethodSet(typ)
	if set == nil {
		log.Fatal("NewMethodSet returned nil")
	}
	var entries []string
	for i := 0; i < set.Len(); i++ {
		selection := set.At(i)
		name := 0
		switch selection.Obj().Name() {
		case "A":
			name = 1
		case "M":
			name = 2
		}
		if selection.Recv() != typ || selection.Kind() != types.MethodVal {
			log.Fatalf("unexpected selection for %s: %v", typ, selection)
		}
		entries = append(entries, entry(name, selection.Index(), selection.Indirect()))
	}
	return render(entries)
}

func build(root, left, right int, pointer bool) types.Type {
	var fields []*types.Var
	for i, embed := range []int{left, right} {
		name := fmt.Sprintf("Leaf%d", i)
		var ty types.Type = integer
		if embed != 0 {
			leaf := named(name, types.NewStruct(nil, nil))
			leaf.AddMethod(method("M", types.NewPointer(leaf)))
			leaf.AddMethod(method("A", leaf))
			ty = leaf
			if embed == 2 {
				ty = types.NewPointer(leaf)
			}
		}
		fields = append(fields, types.NewField(token.NoPos, pkg, name, ty, embed != 0))
	}
	if root == 1 {
		fields = append(fields, types.NewField(token.NoPos, pkg, "M", integer, false))
	}
	n := named("Root", types.NewStruct(fields, nil))
	var ty types.Type = n
	ptr := types.NewPointer(n)
	switch root {
	case 2:
		n.AddMethod(method("M", n))
	case 3:
		n.AddMethod(method("M", ptr))
	}
	if pointer {
		ty = ptr
	}
	return ty
}

func expected(root, left, right int, pointer bool) string {
	var entries []string
	unique := (left == 0) != (right == 0)
	index, embed := 0, left
	if left == 0 {
		index, embed = 1, right
	}
	indirect := pointer || embed == 2
	if unique {
		entries = append(entries, entry(1, []int{index, 1}, indirect))
	}
	switch root {
	case 0:
		if unique && indirect {
			entries = append(entries, entry(2, []int{index, 0}, true))
		}
	case 2, 3:
		if root == 2 || pointer {
			entries = append(entries, entry(2, []int{0}, pointer))
		}
	}
	return render(entries)
}

func main() {
	var input strings.Builder
	var rows, wants []string
	appendCase := func(row string, typ types.Type, want string) {
		if got := actual(typ); got != want {
			log.Fatalf("case [%s]: Go returned %q, want %q", row, got, want)
		}
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, want)
	}
	for root := range 4 {
		for left := range 3 {
			for right := range 3 {
				for ptr := range 2 {
					appendCase(fmt.Sprintf("%d %d %d %d 0", root, left, right, ptr),
						build(root, left, right, ptr == 1), expected(root, left, right, ptr == 1))
				}
			}
		}
	}
	iface := types.NewInterfaceType([]*types.Func{method("M", nil)}, nil).Complete()
	appendCase("0 0 0 0 1", named("Pointer", types.NewPointer(build(2, 0, 0, false))), "empty")
	appendCase("0 0 0 0 2", types.NewPointer(iface), "empty")
	appendCase("0 0 0 0 3", iface, entry(2, []int{0}, true))
	for i, got := range check.LeanRows("godiff-go-types-new-method-set", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic NewMethodSet cases agreed in Go and Lean\n", len(rows))
}
