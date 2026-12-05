package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type group struct {
	names []string
	bound string
}

func observe(named *types.Named) (text string, panicked bool) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			panicked = true
		}
	}()
	return named.String(), false
}

func field(s string) string {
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
	const path = "review.invalid/名"
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "name.go", `package short
type 元[A, B any, C comparable, D any] struct{ V A }
var First 元[int, string, bool, byte]
var Second 元[string, int, bool, byte]
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	pkg, err := new(types.Config).Check(path, fset, []*ast.File{file}, nil)
	if err != nil {
		log.Fatal(err)
	}
	named := func(name string) *types.Named { return pkg.Scope().Lookup(name).Type().(*types.Named) }
	plain := func(owner *types.Package, name string) *types.Named {
		return types.NewNamed(types.NewTypeName(token.NoPos, owner, name, nil), types.Typ[types.Int], nil)
	}
	bound := new(types.Interface).Complete()
	distinct := new(types.Interface).Complete()
	grouped := plain(nil, "Group")
	makeParam := func(name string, constraint types.Type) *types.TypeParam {
		return types.NewTypeParam(types.NewTypeName(token.NoPos, nil, name, nil), constraint)
	}
	grouped.SetTypeParams([]*types.TypeParam{
		makeParam("A", bound), makeParam("B", bound), makeParam("C", distinct), makeParam("D", bound),
	})
	cases := []struct {
		actual     *types.Named
		path, name string
		arguments  []string
		groups     []group
		want       string
		wantPanic  bool
	}{
		{actual: nil, wantPanic: true},
		{actual: new(types.Named), wantPanic: true},
		{actual: plain(types.NewPackage("", "onlyname"), "Local"), name: "Local", want: "Local"},
		{actual: plain(types.NewPackage("raw/\xff", "raw"), "K\x80"), path: "raw/\xff", name: "K\x80", want: "raw/\xff.K\x80"},
		{actual: named("元"), path: path, name: "元",
			groups: []group{{[]string{"A", "B"}, "any"}, {[]string{"C"}, "comparable"}, {[]string{"D"}, "any"}},
			want:   path + ".元[A, B any, C comparable, D any]"},
		{actual: named("First"), path: path, name: "元", arguments: []string{"int", "string", "bool", "byte"},
			want: path + ".元[int, string, bool, byte]"},
		{actual: named("Second"), path: path, name: "元", arguments: []string{"string", "int", "bool", "byte"},
			want: path + ".元[string, int, bool, byte]"},
		{actual: grouped, name: "Group", groups: []group{{[]string{"A", "B"}, "interface{}"},
			{[]string{"C"}, "interface{}"}, {[]string{"D"}, "interface{}"}},
			want: "Group[A, B interface{}, C interface{}, D interface{}]"},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		if got, panicked := observe(c.actual); got != c.want || panicked != c.wantPanic {
			log.Fatalf("case %d: Go result (%q, %t), want (%q, %t)", i, got, panicked, c.want, c.wantPanic)
		}
		if c.wantPanic {
			fmt.Fprintln(&input, -1)
			wants[i] = "panic"
			continue
		}
		tag, count := 0, 0
		if len(c.arguments) != 0 {
			tag, count = 1, len(c.arguments)
		}
		if len(c.groups) != 0 {
			tag, count = 2, len(c.groups)
		}
		fmt.Fprintf(&input, "%d %d %s %s", tag, count, field(c.path), field(c.name))
		for _, arg := range c.arguments {
			fmt.Fprintf(&input, " %s", field(arg))
		}
		for _, g := range c.groups {
			fmt.Fprintf(&input, " %d", len(g.names))
			for _, name := range g.names {
				fmt.Fprintf(&input, " %s", field(name))
			}
			fmt.Fprintf(&input, " %s", field(g.bound))
		}
		fmt.Fprintln(&input)
		wants[i] = outputBytes(c.want)
	}
	for i, got := range check.LeanRows("godiff-go-types-named-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean result %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Named.String controls passed in Go and Lean\n", len(cases))
}
