package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"os"
	"strings"
	"testing"
)

func baseTypeFixtureExpr(tokens []string) ast.Expr {
	switch tokens[0] {
	case "i":
		return ast.NewIdent(tokens[1][1:])
	case "q":
		return &ast.SelectorExpr{X: baseTypeFixtureExpr(tokens[2:]), Sel: ast.NewIdent(tokens[1][1:])}
	case "x":
		return &ast.IndexExpr{X: baseTypeFixtureExpr(tokens[1:]), Index: ast.NewIdent("A")}
	case "l":
		return &ast.IndexListExpr{X: baseTypeFixtureExpr(tokens[1:]), Indices: []ast.Expr{ast.NewIdent("A"), ast.NewIdent("B")}}
	case "p":
		return &ast.ParenExpr{X: baseTypeFixtureExpr(tokens[1:])}
	case "s":
		return &ast.StarExpr{X: baseTypeFixtureExpr(tokens[1:])}
	case "a":
		return &ast.ArrayType{Elt: ast.NewIdent("T")}
	case "f":
		return &ast.FuncType{Params: &ast.FieldList{}}
	case "o":
		return nil
	default:
		panic("unknown base type fixture node: " + tokens[0])
	}
}

func TestGoLeanBaseTypeName(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_DOC_BASE_TYPE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		expr, want, ok := strings.Cut(scanner.Text(), "\t")
		if !ok {
			t.Fatalf("malformed fixture row %q", scanner.Text())
		}
		name, imported := baseTypeName(baseTypeFixtureExpr(strings.Fields(expr)))
		flag := 0
		if imported {
			flag = 1
		}
		if got := fmt.Sprintf("%d _%s", flag, name); got != want {
			t.Fatalf("%s: Go returned %q, want %q", expr, got, want)
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
}
