package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func native(initializer *types.Initializer) (result string, panicked bool) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			panicked = true
		}
	}()
	return initializer.String(), false
}

func encoded(value string) string {
	out := make([]string, len(value))
	for i := range len(value) {
		out[i] = strconv.Itoa(int(value[i]))
	}
	return strings.Join(out, ",")
}

func main() {
	pkg := types.NewPackage("review.invalid/qualifier", "qualifier")
	v := func(name string) *types.Var {
		return types.NewVar(token.Pos(1), pkg, name, types.Typ[types.String])
	}
	root := ast.NewIdent("根")
	f := &ast.CallExpr{Fun: ast.NewIdent("makePair")}
	cases := []struct {
		init     *types.Initializer
		input    string
		want     string
		panicked bool
	}{
		{nil, "-1", "", true},
		{&types.Initializer{}, "10 0 0 0", " = (ast: <nil>)", false},
		{&types.Initializer{Lhs: []*types.Var{}, Rhs: root}, "0 0 0 0", " = 根", false},
		{&types.Initializer{Lhs: []*types.Var{v("")}, Rhs: f}, "12 0 0 1 0", " = makePair()", false},
		{&types.Initializer{Lhs: []*types.Var{v("z\x00\xff"), v(""), v("a,b")}, Rhs: root},
			"0 0 0 3 3 122 0 255 0 3 97 44 98", "z\x00\xff, , a,b = 根", false},
		{&types.Initializer{Lhs: []*types.Var{nil, v("a")}, Rhs: root},
			"0 0 0 2 -1 1 97", "", true},
		{&types.Initializer{Lhs: []*types.Var{v("a"), nil, v("z")}, Rhs: root},
			"0 0 0 3 1 97 -1 1 122", "", true},
		{&types.Initializer{Lhs: []*types.Var{v("a"), nil}}, "10 0 0 2 1 97 -1", "", true},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		if got, panicked := native(c.init); got != c.want || panicked != c.panicked {
			log.Fatalf("case %d: Go result (%q, %t), want (%q, %t)", i, got, panicked, c.want, c.panicked)
		}
		fmt.Fprintln(&input, c.input)
		wants[i] = encoded(c.want)
		if c.panicked {
			wants[i] = "panic"
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-initializer-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean result %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Initializer.String controls passed in Go and Lean\n", len(cases))
}
