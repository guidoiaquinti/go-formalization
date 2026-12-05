package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type field struct{ name, typ string }
type group struct {
	names []string
	bound string
}
type example struct {
	act    *types.Signature
	groups []group
	params []field
	result []field
	mode   int
	tail   field
	want   string
}

func text(s string) string {
	out := make([]string, len(s)+1)
	out[0] = strconv.Itoa(len(s))
	for i := range len(s) {
		out[i+1] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, " ")
}

func outputBytes(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}

func main() {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "signature.go", `package control
type Box[T any] struct{ V T }
func (b Box[T]) Method(n int) (last string, ready bool) { return "", false }
func Generic[A, B any, C comparable, D any](values ...A) (b B, c C, d D) { return }
func Plain(x int) (string, bool) { return "", false }
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := new(types.Config).Check("review.invalid/short", fset, []*ast.File{file}, nil)
	if err != nil {
		log.Fatal(err)
	}
	sig := func(name string) *types.Signature { return pkg.Scope().Lookup(name).Type().(*types.Signature) }
	method := pkg.Scope().Lookup("Box").Type().(*types.Named).Method(0).Type().(*types.Signature)
	v := func(name string, typ types.Type) *types.Var {
		return types.NewVar(token.NoPos, nil, name, typ)
	}
	str := types.Typ[types.String]
	integer := types.Typ[types.Int]
	byteType := types.Universe.Lookup("byte").Type()
	byteSlice := types.NewSlice(byteType)
	namedBytes := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "Bytes", nil), byteSlice, nil)
	newSignature := func(params, result *types.Tuple, variadic bool) *types.Signature {
		return types.NewSignatureType(nil, nil, nil, params, result, variadic)
	}
	cases := []example{
		{act: newSignature(nil, nil, false), want: "func()"},
		{act: newSignature(nil, types.NewTuple(v("", str)), false), result: []field{{"", "string"}}, want: "func() string"},
		{act: newSignature(nil, types.NewTuple(v("é", str)), false), result: []field{{"é", "string"}}, want: "func() (é string)"},
		{act: sig("Plain"), params: []field{{"x", "int"}}, result: []field{{"", "string"}, {"", "bool"}},
			want: "func(x int) (string, bool)"},
		{act: method, params: []field{{"n", "int"}}, result: []field{{"last", "string"}, {"ready", "bool"}},
			want: "func(n int) (last string, ready bool)"},
		{act: sig("Generic"), groups: []group{{[]string{"A", "B"}, "any"}, {[]string{"C"}, "comparable"}, {[]string{"D"}, "any"}},
			result: []field{{"b", "B"}, {"c", "C"}, {"d", "D"}}, mode: 1, tail: field{"values", "A"},
			want: "func[A, B any, C comparable, D any](values ...A) (b B, c C, d D)"},
		{act: newSignature(types.NewTuple(v("n", integer), v("tail", types.NewSlice(str))), nil, true),
			params: []field{{"n", "int"}}, mode: 1, tail: field{"tail", "string"}, want: "func(n int, tail ...string)"},
		{act: newSignature(types.NewTuple(v("", str)), nil, true), mode: 2, tail: field{"", "string"}, want: "func(string...)"},
		{act: newSignature(types.NewTuple(v("b", namedBytes)), nil, true), mode: 2,
			tail: field{"b", "review.invalid/short.Bytes"}, want: "func(b review.invalid/short.Bytes...)"},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		if got := c.act.String(); got != c.want {
			log.Fatalf("case %d: Go result %q, want %q", i, got, c.want)
		}
		fmt.Fprint(&input, len(c.groups))
		for _, g := range c.groups {
			fmt.Fprintf(&input, " %d", len(g.names))
			for _, name := range g.names {
				fmt.Fprintf(&input, " %s", text(name))
			}
			fmt.Fprintf(&input, " %s", text(g.bound))
		}
		for _, fields := range [][]field{c.params, c.result} {
			fmt.Fprintf(&input, " %d", len(fields))
			for _, f := range fields {
				fmt.Fprintf(&input, " %s %s", text(f.name), text(f.typ))
			}
		}
		fmt.Fprintf(&input, " %d", c.mode)
		if c.mode != 0 {
			fmt.Fprintf(&input, " %s %s", text(c.tail.name), text(c.tail.typ))
		}
		fmt.Fprintln(&input)
		wants[i] = outputBytes(c.want)
	}
	for i, got := range check.LeanRows("godiff-go-types-signature-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean result %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Signature.String controls passed in Go and Lean\n", len(cases))
}
