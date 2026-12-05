package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerNil(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_NIL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", `package nilprobe
var N *int
func F() {
	_ = N
	{
		var Y *int = nil
		_ = Y
		var nil = N
		_ = nil
		{ var nil = true; _ = nil }
		{ _ = nil }
	}
	{ _ = N }
}`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg := NewPackage("probe/nil", "nilprobe")
	info := &Info{Scopes: map[ast.Node]*Scope{}}
	check := NewChecker(nil, fs, pkg, info)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	function := file.Decls[1].(*ast.FuncDecl)
	outer := function.Body.List[1].(*ast.BlockStmt)
	nested := outer.List[4].(*ast.BlockStmt)
	sibling := outer.List[5].(*ast.BlockStmt)
	clean := function.Body.List[2].(*ast.BlockStmt)
	scopes := []*Scope{pkg.Scope(), info.Scopes[file], info.Scopes[function.Type], info.Scopes[outer],
		info.Scopes[nested], info.Scopes[sibling], info.Scopes[clean]}
	outerStart := scopes[3].Lookup("nil").scopePos()
	nestedStart := scopes[4].Lookup("nil").scopePos()
	positions := []token.Pos{token.NoPos, outerStart - 1, outerStart, nestedStart - 1, nestedStart}
	names := []string{"nil", "N", "int", "missing", "true"}
	nameIDs := make(map[string]int, len(names))
	for i, name := range names {
		nameIDs[name] = i
	}
	expressions := []string{"nil", "N", "int", "missing", "(*int)(nil)", "nil.field", "0", "true"}
	for _, scope := range scopes {
		check.scope = scope
		var scopeWire strings.Builder
		for outer := scope; outer != nil; outer = outer.Parent() {
			for i, name := range names {
				if obj := outer.Lookup(name); obj != nil {
					kind := 0
					if _, predeclared := obj.(*Nil); predeclared {
						kind = 1
					}
					fmt.Fprintf(&scopeWire, " %d %d %d", i, obj.scopePos(), kind)
				}
			}
			scopeWire.WriteString(" -1")
		}
		for _, pos := range positions {
			check.exprPos = pos
			posCode := int(pos)
			if pos == token.NoPos {
				posCode = -1
			}
			fmt.Fprintf(rows, "-1 0 %d%s|%t\n", posCode, scopeWire.String(), check.isNil(nil))
			for _, text := range expressions {
				for depth := 0; depth <= 5; depth++ {
					e, err := parser.ParseExprFrom(fs, "test.go", strings.Repeat("(", depth)+text+strings.Repeat(")", depth), 0)
					if err != nil {
						t.Fatal(err)
					}
					name := -1
					if id, ok := ast.Unparen(e).(*ast.Ident); ok {
						name = nameIDs[id.Name]
					}
					fmt.Fprintf(rows, "%d %d %d%s|%t\n", name, depth, posCode, scopeWire.String(), check.isNil(e))
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
