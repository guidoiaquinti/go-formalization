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

type leaf struct {
	typ  types.Type
	text string
}

type field struct {
	name string
	leaf
}

func (f field) variable() *types.Var {
	return types.NewVar(token.NoPos, nil, f.name, f.typ)
}

type group struct {
	names []string
	bound leaf
}

func appendText(row *[]int, text string) {
	*row = append(*row, len(text))
	for _, b := range []byte(text) {
		*row = append(*row, int(b))
	}
}

func appendField(row *[]int, f field) {
	appendText(row, f.name)
	appendText(row, f.text)
}

func fields(row *[]int, fs []field) []*types.Var {
	*row = append(*row, len(fs))
	var out []*types.Var
	for _, f := range fs {
		appendField(row, f)
		out = append(out, f.variable())
	}
	return out
}

func profile(groups []group, params, results []field, tail *field, mode int, recv *types.Var) ([]int, string) {
	row := []int{len(groups)}
	var tp []*types.TypeParam
	for _, g := range groups {
		row = append(row, len(g.names))
		for _, name := range g.names {
			appendText(&row, name)
			tp = append(tp, types.NewTypeParam(types.NewTypeName(token.NoPos, nil, name, nil), g.bound.typ))
		}
		appendText(&row, g.bound.text)
	}
	ps := fields(&row, params)
	rs := fields(&row, results)
	row = append(row, mode)
	if tail != nil {
		appendField(&row, *tail)
		f := *tail
		if mode == 1 {
			f.typ = types.NewSlice(f.typ)
		}
		ps = append(ps, f.variable())
	}
	sig := types.NewSignatureType(recv, nil, tp, types.NewTuple(ps...), types.NewTuple(rs...), tail != nil)
	return row, sig.String()
}

func decimalBytes(text string) string {
	out := make([]string, len(text))
	for i, b := range []byte(text) {
		out[i] = strconv.Itoa(int(b))
	}
	return strings.Join(out, ",")
}

func run() error {
	integer := leaf{types.Typ[types.Int], "int"}
	str := leaf{types.Typ[types.String], "string"}
	boolean := leaf{types.Typ[types.Bool], "bool"}
	pkg := types.NewPackage("example.org/dep", "short")
	named := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "値", nil), integer.typ, nil)
	external := leaf{named, "example.org/dep.値"}
	slice := leaf{types.NewSlice(external.typ), "[]example.org/dep.値"}
	pointer := leaf{types.NewPointer(boolean.typ), "*bool"}
	catalog := []field{{"", integer}, {"x", str}, {"変", slice}, {"_", pointer}, {"", external}, {"ok", boolean}}
	var shapes [][]field
	shapes = append(shapes, nil)
	for _, f := range catalog {
		shapes = append(shapes, []field{f})
		for _, g := range catalog {
			shapes = append(shapes, []field{f, g})
		}
	}
	any := leaf{types.Universe.Lookup("any").Type(), "any"}
	comparable := leaf{types.Universe.Lookup("comparable").Type(), "comparable"}
	generics := [][]group{
		nil,
		{{[]string{"T"}, any}},
		{{[]string{"T", "U"}, any}},
		{{[]string{"T"}, any}, {[]string{"U"}, comparable}},
		{{[]string{"T", "U"}, comparable}, {[]string{"V"}, any}},
		{{[]string{"T"}, any}, {[]string{"U"}, comparable}, {[]string{"V"}, any}},
	}
	var input strings.Builder
	var outputs []string
	add := func(row []int, got string) {
		for _, word := range row {
			fmt.Fprintf(&input, "%d ", word)
		}
		input.WriteByte('\n')
		outputs = append(outputs, decimalBytes(got))
	}
	for _, gs := range generics {
		for _, ps := range shapes {
			for _, rs := range shapes {
				add(profile(gs, ps, rs, nil, 0, nil))
				for _, tail := range catalog {
					add(profile(gs, ps, rs, &tail, 1, nil))
				}
				stringTail := field{"s", str}
				add(profile(gs, ps, rs, &stringTail, 2, nil))
			}
		}
	}
	add(profile(nil, []field{{"x", external}}, []field{{"", boolean}}, nil, 0, field{"r", external}.variable()))
	add([]int{0, 0, 0, 0}, new(types.Signature).String())

	for i, actual := range check.LeanRows("godiff-go-types-signature-string", len(outputs), strings.NewReader(input.String())) {
		if actual != outputs[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, actual, outputs[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d go/types.Signature.String profiles.\n", len(outputs))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
