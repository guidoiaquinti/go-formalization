package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"
)

func TestGoLeanTypesContextLookup(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONTEXT_LOOKUP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	bound := NewInterfaceType(nil, nil).Complete()
	pkg := NewPackage("probe/context-lookup", "probe")
	generic := func(name string) *Signature {
		param := NewTypeParam(NewTypeName(1, pkg, name, nil), bound)
		return NewSignatureType(nil, nil, []*TypeParam{param},
			NewTuple(NewParam(2, pkg, "arg", param)), nil, false)
	}
	a, b := generic("P"), generic("Q")
	named := NewNamed(NewTypeName(3, pkg, "Named", nil), NewStruct(nil, nil), nil)
	integer, text := Typ[Int], Typ[String]
	firstSlice, secondSlice := NewSlice(integer), NewSlice(integer)
	if a == b || !Identical(a, b) || firstSlice == secondSlice || !Identical(firstSlice, secondSlice) {
		t.Fatal("independent descriptor fixture identities invalid")
	}
	type node struct {
		typ   Type
		class int
	}
	aNode, bNode, namedNode := node{a, 0}, node{b, 0}, node{named, 1}
	intNode, textNode := node{integer, 2}, node{text, 3}
	sliceOne, sliceTwo := node{firstSlice, 4}, node{secondSlice, 4}
	type key struct {
		origin node
		args   []node
	}
	native := func(args []node) []Type {
		if args == nil {
			return nil
		}
		result := make([]Type, len(args))
		for i, node := range args {
			result[i] = node.typ
		}
		return result
	}
	idEqual := func(a, b key) bool {
		return a.origin.class == b.origin.class &&
			slices.EqualFunc(a.args, b.args, func(x, y node) bool { return x.class == y.class })
	}
	type row struct {
		hash   int
		key    key
		result Type
	}
	rowsFor := func(sequence []int) []row {
		candidates := []key{
			{aNode, []node{sliceOne}},
			{bNode, []node{sliceTwo}},
			{aNode, []node{intNode, textNode}},
			{aNode, []node{textNode, intNode}},
			{namedNode, []node{sliceTwo}},
		}
		entries := make([]row, 0, len(sequence)+2)
		for i, item := range sequence {
			value := NewSlice(NewArray(intNode.typ, int64(i+1)))
			entries = append(entries, row{0, candidates[item], value})
		}
		// An exact hit in a different bucket cannot affect the target.
		entries = append(entries, row{1, key{aNode, []node{sliceTwo}}, NewSlice(Typ[Bool])},
			row{1, key{aNode, nil}, NewSlice(text)})
		return entries
	}
	label := map[Type]int{}
	identity := func(value Type) int {
		if id, ok := label[value]; ok {
			return id
		}
		id := len(label) + 1
		label[value] = id
		return id
	}
	add := func(ctx *Context, entries []row, hash int, search key) {
		t.Helper()
		var want Type
		if len(entries) > 0 {
			for _, entry := range entries {
				if entry.hash == hash && idEqual(search, entry.key) {
					want = entry.result
					break
				}
			}
		}
		got := ctx.lookup(strconv.Itoa(hash), search.origin.typ, native(search.args))
		if got != want {
			t.Fatalf("bucket %d, query %v, got %v at %p, want %v at %p", hash, search, got, got, want, want)
		}
		fmt.Fprintf(rows, "%d %d %d", hash, search.origin.class, len(search.args))
		for _, arg := range search.args {
			fmt.Fprintf(rows, " %d", arg.class)
		}
		for _, entry := range entries {
			fmt.Fprintf(rows, " %d %d %d %d", entry.hash, entry.key.origin.class, identity(entry.result), len(entry.key.args))
			for _, arg := range entry.key.args {
				fmt.Fprintf(rows, " %d", arg.class)
			}
		}
		if got == nil {
			fmt.Fprintln(rows, "|nil")
		} else {
			fmt.Fprintf(rows, "|%d\n", identity(got))
		}
	}
	queries := []key{
		{aNode, []node{sliceOne}}, {bNode, []node{sliceTwo}}, {namedNode, []node{sliceOne}},
		{aNode, []node{intNode, textNode}}, {aNode, []node{textNode, intNode}},
		{aNode, []node{intNode}}, {aNode, []node{sliceOne, intNode}},
		{aNode, nil}, {bNode, []node{}},
	}
	var visit func([]int, int)
	visit = func(sequence []int, remaining int) {
		if remaining > 0 {
			for n := range 5 {
				visit(append(sequence, n), remaining-1)
			}
			return
		}
		entries := rowsFor(sequence)
		ctx := NewContext()
		for _, entry := range entries {
			h := strconv.Itoa(entry.hash)
			ctx.typeMap[h] = append(ctx.typeMap[h], ctxtEntry{entry.key.origin.typ, native(entry.key.args), entry.result})
		}
		for hash := range 3 {
			for _, query := range queries {
				add(ctx, entries, hash, query)
			}
		}
	}
	for length := range 4 {
		visit(nil, length)
	}
	var uninitialized Context
	add(&uninitialized, nil, 0, queries[0])
	add(NewContext(), nil, 0, queries[0])
	actual, err := Instantiate(nil, a, []Type{integer}, false)
	if err != nil {
		t.Fatal(err)
	}
	seeded := NewContext()
	regular := row{2, key{aNode, []node{intNode}}, actual}
	seeded.update("2", a, []Type{integer}, actual)
	add(seeded, []row{regular}, 2, key{bNode, []node{intNode}})
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
