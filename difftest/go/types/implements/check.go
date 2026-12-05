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

const (
	all = iota
	method
	exactInt
	underInt
	underIntOrString
	bottom
	comparable
	intMethod
	underSlice
)

type source struct {
	name                        string
	typ                         types.Type
	id, underlying, meth, iface int
	comparable, specComparable  bool
	invalid, invalidBase        bool
	accepts                     []int
}

func targets(pkg *types.Package, integer, text, slice types.Type) []*types.Interface {
	makeInterface := func(methods []*types.Func, embeds ...types.Type) *types.Interface {
		return types.NewInterfaceType(methods, embeds).Complete()
	}
	union := func(terms ...*types.Term) *types.Union { return types.NewUnion(terms) }
	m := types.NewFunc(token.NoPos, pkg, "M", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	ms := []*types.Func{m}
	ints := union(types.NewTerm(true, integer))
	strings := union(types.NewTerm(true, text))
	return []*types.Interface{
		makeInterface(nil),
		makeInterface(ms),
		makeInterface(nil, integer),
		makeInterface(nil, ints),
		makeInterface(nil, union(types.NewTerm(true, integer), types.NewTerm(true, text))),
		makeInterface(nil, ints, strings),
		makeInterface(nil, types.Universe.Lookup("comparable").Type()),
		makeInterface(ms, ints),
		makeInterface(nil, union(types.NewTerm(true, slice))),
	}
}

func main() {
	pkg := types.NewPackage("test/implements", "fixture")
	intType, strType := types.Typ[types.Int], types.Typ[types.String]
	invalid := types.Typ[types.Invalid]
	slice := types.NewSlice(intType)
	ifaces := targets(pkg, intType, strType, slice)
	makeNamed := func(name string, underlying types.Type, mType int) *types.Named {
		n := types.NewNamed(types.NewTypeName(token.NoPos, pkg, name, nil), underlying, nil)
		recv := types.NewVar(token.NoPos, pkg, "", n)
		var results *types.Tuple
		if mType == 2 {
			results = types.NewTuple(types.NewVar(token.NoPos, nil, "", intType))
		}
		sig := types.NewSignatureType(recv, nil, nil, nil, results, false)
		n.AddMethod(types.NewFunc(token.NoPos, pkg, "M", sig))
		return n
	}
	namedInt := makeNamed("NamedInt", intType, 1)
	wrongMethod := makeNamed("Wrong", intType, 2)
	alias := types.NewAlias(types.NewTypeName(token.NoPos, pkg, "AliasInt", nil), namedInt)
	sources := []source{
		{name: "invalid", typ: invalid, id: 8, underlying: 8, iface: -1, invalid: true, accepts: []int{all}},
		{name: "pointer to invalid", typ: types.NewPointer(invalid), id: 9, underlying: 9, iface: -1, invalidBase: true, accepts: []int{all, method, exactInt, underInt, underIntOrString, bottom, comparable, intMethod, underSlice}},
		{name: "int", typ: intType, id: 1, underlying: 1, iface: -1, comparable: true, accepts: []int{all, exactInt, underInt, underIntOrString, comparable}},
		{name: "string", typ: strType, id: 2, underlying: 2, iface: -1, comparable: true, accepts: []int{all, underIntOrString, comparable}},
		{name: "slice", typ: slice, id: 3, underlying: 3, iface: -1, accepts: []int{all, underSlice}},
		{name: "named int", typ: namedInt, id: 4, underlying: 1, meth: 1, iface: -1, comparable: true, accepts: []int{all, method, underInt, underIntOrString, comparable, intMethod}},
		{name: "alias", typ: alias, id: 4, underlying: 1, meth: 1, iface: -1, comparable: true, accepts: []int{all, method, underInt, underIntOrString, comparable, intMethod}},
		{name: "wrong method signature", typ: wrongMethod, id: 5, underlying: 1, meth: 2, iface: -1, comparable: true, accepts: []int{all, underInt, underIntOrString, comparable}},
	}
	interfaceCases := []struct {
		tag        int
		method     int
		comparable bool
		accepts    []int
	}{
		{all, 0, false, []int{all}},
		{method, 1, false, []int{all, method}},
		{exactInt, 0, true, []int{all, exactInt, underInt, underIntOrString, comparable}},
		{underInt, 0, true, []int{all, underInt, underIntOrString, comparable}},
		{underIntOrString, 0, true, []int{all, underIntOrString, comparable}},
		{bottom, 0, false, []int{all, method, exactInt, underInt, underIntOrString, bottom, comparable, intMethod, underSlice}},
		{comparable, 0, true, []int{all, comparable}},
		{intMethod, 1, true, []int{all, method, underInt, underIntOrString, comparable, intMethod}},
		{underSlice, 0, false, []int{all, underSlice}},
	}
	for i, entry := range interfaceCases {
		sources = append(sources, source{name: fmt.Sprintf("interface %d", i), typ: ifaces[entry.tag],
			id: 10 + i, underlying: 10 + i, iface: entry.tag, meth: entry.method, comparable: entry.comparable, accepts: entry.accepts})
	}

	// Interfaces are spec-comparable, and this includes composites whose
	// elements or fields are interfaces. Their values can still panic at run time.
	iface := ifaces[all]
	record := types.NewStruct([]*types.Var{types.NewField(token.NoPos, pkg, "X", iface, false)}, nil)
	sources = append(sources,
		source{name: "struct with any field", typ: record, id: 20, underlying: 20, iface: -1, specComparable: true, accepts: []int{all}},
		source{name: "array of any", typ: types.NewArray(iface, 2), id: 21, underlying: 21, iface: -1, specComparable: true, accepts: []int{all}},
		source{name: "array of slices", typ: types.NewArray(slice, 2), id: 22, underlying: 22, iface: -1, accepts: []int{all}},
	)

	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	var input strings.Builder
	var expected, descriptions []string
	for _, src := range sources {
		for tag, dst := range ifaces {
			wantImplements := slices.Contains(src.accepts, tag)
			if got := types.Implements(src.typ, dst); got != wantImplements {
				log.Fatalf("%s to %d (%s): Implements returned %t, want %t", src.name, tag, dst, got, wantImplements)
			}
			specComparable := src.comparable || src.specComparable || src.iface >= 0
			wantSatisfies := wantImplements || src.invalid || tag == comparable && specComparable
			if got := types.Satisfies(src.typ, dst); got != wantSatisfies {
				log.Fatalf("%s to %d (%s): Satisfies returned %t, want %t", src.name, tag, dst, got, wantSatisfies)
			}
			fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d\n", bit(!src.invalid), bit(src.invalidBase),
				src.id, src.underlying, src.meth, src.iface, bit(src.comparable), bit(specComparable), tag)
			expected = append(expected, fmt.Sprintf("%t %t", wantImplements, wantSatisfies))
			descriptions = append(descriptions, fmt.Sprintf("%s to %d", src.name, tag))
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-implements", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("%s: Lean returned %q, want %q", descriptions[i], got, expected[i])
		}
	}
	fmt.Printf("%d Implements and Satisfies cases agreed in Go and Lean\n", len(expected))
}
