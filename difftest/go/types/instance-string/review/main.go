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

func codePoints(s string) string {
	out := []string{strconv.Itoa(len([]rune(s)))}
	for _, r := range s {
		out = append(out, strconv.Itoa(int(r)))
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
	file, err := parser.ParseFile(fset, "instance.go", `package control
type 根[T, U any] struct{ First T; Second U }
var Value 根[int, string]
`, 0)
	if err != nil {
		log.Fatal(err)
	}
	info := &types.Info{Instances: make(map[*ast.Ident]types.Instance)}
	if _, err := new(types.Config).Check("review.invalid/instance", fset, []*ast.File{file}, info); err != nil {
		log.Fatal(err)
	}
	var named types.Instance
	for id, inst := range info.Instances {
		if id.Name == "根" {
			named = inst
		}
	}
	if named.TypeArgs.Len() != 2 || named.Type == nil {
		log.Fatal("missing two-argument named instance")
	}
	cases := []struct {
		actual types.Instance
		args   []string
		kind   int
		typ    string
		want   string
	}{
		{types.Instance{}, nil, 0, "", "<nil>%!s(<nil>)"},
		{types.Instance{Type: (*types.Pointer)(nil)}, nil, 1, "", "<nil><nil>"},
		{types.Instance{Type: types.NewSlice(types.Typ[types.String])}, nil, 2, "[]string", "<nil>[]string"},
		{types.Instance{TypeArgs: named.TypeArgs}, []string{"int", "string"}, 0, "", "[int, string]%!s(<nil>)"},
		{types.Instance{TypeArgs: named.TypeArgs, Type: (*types.Named)(nil)}, []string{"int", "string"}, 1, "", "[int, string]<nil>"},
		{named, []string{"int", "string"}, 2, "review.invalid/instance.根[int, string]", "[int, string]review.invalid/instance.根[int, string]"},
	}
	var input strings.Builder
	wants := make([]string, len(cases))
	for i, c := range cases {
		if got := c.actual.String(); got != c.want {
			log.Fatalf("case %d: Go result %q, want %q", i, got, c.want)
		}
		count := len(c.args)
		if c.args == nil {
			count = -1
		}
		fmt.Fprintf(&input, "%d %d", count, c.kind)
		for _, arg := range c.args {
			fmt.Fprintf(&input, " %s", codePoints(arg))
		}
		fmt.Fprintf(&input, " %s\n", codePoints(c.typ))
		wants[i] = outputBytes(c.want)
	}
	for i, got := range check.LeanRows("godiff-go-types-instance-string", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case %d: Lean result %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d independent Instance.String controls passed in Go and Lean\n", len(cases))
}
