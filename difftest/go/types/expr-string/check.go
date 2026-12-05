package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type example struct{ source, want string }

func examples(i, j, k int) []example {
	x, y, z := fmt.Sprintf("x%d", i), fmt.Sprintf("x%d", j), fmt.Sprintf("x%d", k)
	n := strconv.Itoa(i)
	return []example{
		{x, x},
		{n, n},
		{"", "...int"},
		{"func(int) { panic(\"body\") }", "(func(int) literal)"},
		{"[]int{}", "[]int{}"},
		{"[]int{1,2}", "[]int{…}"},
		{"(" + x + "+" + y + ")", "(" + x + " + " + y + ")"},
		{x + "." + y, x + "." + y},
		{x + "[" + y + "]", x + "[" + y + "]"},
		{x + "[" + y + "," + z + "]", x + "[" + y + ", " + z + "]"},
		{x + "[:" + y + "]", x + "[:" + y + "]"},
		{x + "[" + y + ":" + z + ":" + n + "]", x + "[" + y + ":" + z + ":" + n + "]"},
		{x + ".(int)", x + ".(int)"},
		{x + "(" + y + "," + z + "...)", x + "(" + y + ", " + z + "...)"},
		{"*" + x, "*" + x},
		{"!" + x, "!" + x},
		{x + "<<" + y, x + " << " + y},
		{"[" + n + "]int", "[" + n + "]int"},
		{"struct{" + x + " int `tag`;" + y + " string}", "struct{" + x + " int; " + y + " string}"},
		{"func(" + x + " int) string", "func(" + x + " int) string"},
		{"func(int) (" + x + " string," + y + " int)", "func(int) (" + x + " string, " + y + " int)"},
		{"interface{" + x + "() int;" + z + "}", "interface{" + x + "() int; " + z + "}"},
		{"map[" + x + "][]" + y, "map[" + x + "][]" + y},
		{"chan " + x, "chan " + x},
		{"chan<- " + x, "chan<- " + x},
		{"<-chan " + x, "<-chan " + x},
		{"", "(ast: <nil>)"},
		{"", "(ast: *ast.BadExpr)"},
	}
}

func main() {
	var input strings.Builder
	var rows, expected []string
	for i := range 12 {
		for j := range 12 {
			for k := range 12 {
				for tag, c := range examples(i, j, k) {
					var expr ast.Expr
					switch tag {
					case 2:
						expr = &ast.Ellipsis{Elt: ast.NewIdent("int")}
					case 26:
					case 27:
						expr = &ast.BadExpr{}
					default:
						var err error
						expr, err = parser.ParseExpr(c.source)
						if err != nil {
							log.Fatal(err)
						}
					}
					row := fmt.Sprintf("%d %d %d %d", tag, i, j, k)
					if got := types.ExprString(expr); got != c.want {
						log.Fatalf("case [%s], %q: Go returned %q, want %q", row, c.source, got, c.want)
					}
					fmt.Fprintln(&input, row)
					rows = append(rows, row)
					expected = append(expected, c.want)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-expr-string", len(rows), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic ExprString cases agreed in Go and Lean\n", len(rows))
}
