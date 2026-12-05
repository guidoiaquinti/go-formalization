package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"testing"
)

func TestGoLeanTypesMentions(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_MENTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var classes []Type
	id := func(typ Type) int {
		for i, representative := range classes {
			if Identical(typ, representative) {
				return i
			}
		}
		classes = append(classes, typ)
		return len(classes) - 1
	}
	type tree struct {
		typ      Type
		encoding []int
		leaves   []int
	}
	leaf := func(t Type) tree {
		identity := id(t)
		return tree{t, []int{0, identity}, []int{identity}}
	}
	branch := func(kind int, t Type, children []tree) tree {
		result := tree{typ: t, encoding: []int{kind, len(children)}}
		for _, child := range children {
			result.encoding = append(result.encoding, child.encoding...)
			result.leaves = append(result.leaves, child.leaves...)
		}
		return result
	}
	iface := func(methods []*Func, children ...tree) tree {
		embedded := make([]Type, len(children))
		for i, child := range children {
			embedded[i] = child.typ
		}
		return branch(1, NewInterfaceType(methods, embedded), children)
	}
	union := func(tilde bool, children ...tree) tree {
		terms := make([]*Term, len(children))
		for i, child := range children {
			terms[i] = NewTerm(tilde, child.typ)
		}
		return branch(2, NewUnion(terms), children)
	}
	pkg := NewPackage("probe/mentions", "probe")
	integer, text, boolean := leaf(Typ[Int]), leaf(Typ[String]), leaf(Typ[Bool])
	named := leaf(NewNamed(NewTypeName(1, pkg, "N", nil), integer.typ, nil))
	alias := leaf(NewAlias(NewTypeName(2, pkg, "A", nil), integer.typ))
	list := leaf(NewSlice(text.typ))
	list2 := leaf(NewSlice(text.typ))
	pointer := leaf(NewPointer(named.typ))
	signature := leaf(NewSignatureType(nil, nil, nil, nil, NewTuple(NewParam(3, pkg, "", integer.typ)), false))
	method := NewFunc(4, pkg, "Method", signature.typ.(*Signature))
	normal := union(false, integer, text)
	approximation := union(true, integer, list)
	shallow := iface(nil, normal)
	constrained := leaf(NewNamed(NewTypeName(5, pkg, "Constraint", nil), shallow.typ, nil))
	aliasedInterface := leaf(NewAlias(NewTypeName(6, pkg, "IAlias", nil), shallow.typ))
	nested := iface(nil, iface(nil, normal), iface(nil, approximation))
	incompatible := iface(nil, iface(nil, integer), iface(nil, text))
	methods := iface([]*Func{method})
	withMethod := iface([]*Func{method}, normal)
	deeper := nested
	for range 4 {
		deeper = iface(nil, deeper)
	}
	all := []tree{integer, text, boolean, named, alias, list, list2, pointer, signature, normal, approximation,
		shallow, constrained, aliasedInterface, nested, incompatible, methods, withMethod, deeper, iface(nil)}
	queries := []Type{integer.typ, text.typ, boolean.typ, named.typ, alias.typ, list.typ, list2.typ, pointer.typ,
		signature.typ, normal.typ, approximation.typ, shallow.typ, constrained.typ, aliasedInterface.typ,
		nested.typ, methods.typ, NewSlice(integer.typ)}
	for index, fixture := range all {
		for _, query := range queries {
			queryID := id(query)
			expected := slices.Contains(fixture.leaves, queryID)
			actual := mentions(fixture.typ, query)
			if actual != expected {
				t.Fatalf("fixture %d: mentions(%v, %v) = %t, want %t", index, fixture.typ, query, actual, expected)
			}
			fmt.Fprint(rows, queryID)
			for _, token := range fixture.encoding {
				fmt.Fprintf(rows, " %d", token)
			}
			fmt.Fprintf(rows, "|%t\n", actual)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
