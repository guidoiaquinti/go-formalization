package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var owner = types.NewPackage("test/owner", "owner")
var foreign = types.NewPackage("test/foreign", "foreign")

type fixture struct {
	wrapper, layout, tag int
	typ                  types.Type
}

func makeFixture(wrapper, layout, tag int) fixture {
	integer, text := types.Typ[types.Int], types.Typ[types.String]
	makeField := func(pkg *types.Package, name string, typ types.Type, embedded bool) *types.Var {
		return types.NewField(token.NoPos, pkg, name, typ, embedded)
	}
	first := makeField(owner, "int", integer, false)
	second := makeField(owner, "x", text, false)
	switch layout {
	case 2:
		second = makeField(foreign, "x", text, false)
	case 3:
		second = makeField(owner, "y", text, false)
	case 4:
		first = makeField(owner, "int", integer, true)
	case 5:
		second = makeField(owner, "x", integer, false)
	}
	fields := []*types.Var{first, second}
	tags := []string{fmt.Sprintf("tag%d", tag), fmt.Sprintf("tag%d", tag+1)}
	if layout == 1 {
		fields[0], fields[1] = fields[1], fields[0]
		tags[0], tags[1] = tags[1], tags[0]
	}
	if layout == 6 {
		fields, tags = fields[:1], tags[:1]
	}
	shape := types.NewStruct(fields, tags)
	var typ types.Type = shape
	switch wrapper {
	case 1:
		typ = types.NewPointer(shape)
	case 2:
		typ = types.NewSlice(shape)
	case 3:
		typ = types.NewArray(shape, 1)
	case 4:
		typ = types.NewArray(shape, 2)
	case 5:
		typ = types.NewMap(text, types.NewPointer(shape))
	case 6, 8:
		name := "result"
		var recv *types.Var
		if wrapper == 8 {
			name = "other"
			recv = types.NewVar(token.NoPos, owner, "recv", integer)
		}
		result := types.NewTuple(types.NewVar(token.NoPos, owner, name, shape))
		typ = types.NewSignatureType(recv, nil, nil, nil, result, false)
	case 7:
		typ = types.NewAlias(types.NewTypeName(token.NoPos, owner, "Alias", nil), shape)
	}
	return fixture{wrapper, layout, tag, typ}
}

func shapeClass(wrapper int) int {
	switch wrapper {
	case 7:
		return 0
	case 8:
		return 6
	}
	return wrapper
}

func main() {
	var fixtures []fixture
	for wrapper := range 9 {
		for layout := range 7 {
			for tag := range 3 {
				fixtures = append(fixtures, makeFixture(wrapper, layout, tag))
			}
		}
	}
	var input strings.Builder
	var expected, rows []string
	for _, left := range fixtures {
		for _, right := range fixtures {
			wantIgnoreTags := shapeClass(left.wrapper) == shapeClass(right.wrapper) && left.layout == right.layout
			row := fmt.Sprintf("%d %d %d %d %d %d", left.wrapper, left.layout, left.tag,
				right.wrapper, right.layout, right.tag)
			wantIdentical := wantIgnoreTags && left.tag == right.tag
			if got := types.Identical(left.typ, right.typ); got != wantIdentical {
				log.Fatalf("case [%s], %s vs %s: Identical returned %t, want %t", row, left.typ, right.typ, got, wantIdentical)
			}
			if got := types.IdenticalIgnoreTags(left.typ, right.typ); got != wantIgnoreTags {
				log.Fatalf("case [%s], %s vs %s: IdenticalIgnoreTags returned %t, want %t", row, left.typ, right.typ, got, wantIgnoreTags)
			}
			fmt.Fprintln(&input, row)
			rows = append(rows, row)
			expected = append(expected, fmt.Sprintf("%t %t", wantIdentical, wantIgnoreTags))
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-identical-ignore-tags", len(rows), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d cases each for Identical and IdenticalIgnoreTags agreed in Go and Lean\n", len(rows))
}
