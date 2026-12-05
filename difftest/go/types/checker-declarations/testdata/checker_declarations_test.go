package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCheckerDeclarations(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_DECLARATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	type fixture struct {
		check       *Checker
		fs          *token.FileSet
		pkg         *Package
		diagnostics *[]Error
	}
	collect := func(src string) fixture {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "decls.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg := NewPackage("probe/decls", "decls")
		var diagnostics []Error
		check := NewChecker(&Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, nil)
		check.initFiles([]*ast.File{file})
		check.collectObjects()
		if len(diagnostics) != 0 {
			t.Fatalf("collection: %v", diagnostics)
		}
		return fixture{check, fs, pkg, &diagnostics}
	}
	for kind := 0; kind < 5; kind++ {
		for n := 0; n <= 16; n++ {
			decl := []string{"const X = C + 1", "var X = C", "type X bool", "var X = Missing", "var X uint8 = 256+C"}[kind]
			src := fmt.Sprintf("package decls\n%s\nconst C = %d\n", decl, n)
			p := collect(src)
			x, c := p.pkg.Scope().Lookup("X"), p.pkg.Scope().Lookup("C")
			check := p.check
			check.scope = p.pkg.Scope()
			if x == nil || c == nil || x.Type() != nil || c.Type() != nil {
				t.Fatalf("unexpected pre-check objects %v %v", x, c)
			}
			check.objDecl(x)
			diagnostics := *p.diagnostics
			after := x.Type()
			check.objDecl(x)
			if check.scope != p.pkg.Scope() || check.decl != nil || len(check.objPath) != 0 || len(check.objPathIdx) != 0 || x.Type() != after || len(diagnostics) != len(*p.diagnostics) {
				t.Fatal("objDecl failed to restore environment or was not idempotent")
			}
			dep := kind == 0 || kind == 1 || kind == 4
			if check.objMap[x].deps[c] != dep || len(check.objMap[x].deps) > 1 || (c.Type() != nil) != dep {
				t.Fatalf("unexpected dependencies for %q: %v (C type %v)", decl, check.objMap[x].deps, c.Type())
			}
			if dep && c.(*Const).Val().ExactString() != fmt.Sprint(n) {
				t.Fatalf("wrong dependency value: %v", c)
			}
			result := ""
			switch kind {
			case 0:
				if x.Type() != Typ[UntypedInt] || x.(*Const).Val().ExactString() != fmt.Sprint(n+1) {
					t.Fatalf("unexpected constant: %v", x)
				}
				result = fmt.Sprintf("const:%d", n+1)
			case 1:
				if x.Type() != Typ[Int] {
					t.Fatalf("unexpected inferred variable: %v", x)
				}
				result = "var:int"
			case 2:
				named, ok := x.Type().(*Named)
				if !ok || named.Obj() != x || named.Underlying() != Typ[Bool] {
					t.Fatalf("unexpected named type: %v", x)
				}
				result = "type:bool"
			case 3:
				if x.Type() != Typ[Invalid] {
					t.Fatalf("undefined initializer left type %v", x.Type())
				}
				result = "var:invalid"
			case 4:
				if x.Type() != Typ[Uint8] {
					t.Fatalf("overflow initializer changed declared type %v", x.Type())
				}
				result = "var:uint8"
			}
			if kind >= 3 {
				code, token := UndeclaredName, "Missing"
				if kind == 4 {
					code, token = NumericOverflow, "256"
				}
				offset := strings.Index(src, token)
				if len(diagnostics) != 1 || diagnostics[0].go116code != code || p.fs.Position(diagnostics[0].Pos).Offset != offset {
					t.Fatalf("%q: got %v, want %v at offset %d", src, diagnostics, code, offset)
				}
				result += fmt.Sprintf("@%d", offset)
			} else if len(diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diagnostics)
			}
			fmt.Fprintf(rows, "0 %d %d|%s:%t\n", kind, n, result, dep)
		}
	}
	for active := 0; active < 2; active++ {
		for prior := 0; prior < 3; prior++ {
			for target := 0; target < 4; target++ {
				p := collect("package decls; var X = Y; var Y = 1")
				x, y := p.pkg.Scope().Lookup("X"), p.pkg.Scope().Lookup("Y")
				d := p.check.objMap[x]
				keys := []Object{x, y, NewVar(token.NoPos, p.pkg, "Y", Typ[Int]), Universe.Lookup("int")}
				switch prior {
				case 1:
					d.deps = map[Object]bool{x: true}
				case 2:
					d.deps = map[Object]bool{y: true}
				}
				if active == 1 {
					p.check.decl = d
				}
				p.check.addDeclDep(keys[target])
				p.check.addDeclDep(keys[target])
				wantX := prior == 1 || (active == 1 && target == 0)
				wantY := prior == 2 || (active == 1 && target == 1)
				count := 0
				if wantX {
					count++
				}
				if wantY {
					count++
				}
				if len(d.deps) != count || d.deps[x] != wantX || d.deps[y] != wantY || (d.deps == nil) != (count == 0) || len(*p.diagnostics) != 0 {
					t.Fatalf("active=%d prior=%d target=%d: unexpected deps %v", active, prior, target, d.deps)
				}
				fmt.Fprintf(rows, "1 %d %d %d|%t:%t\n", active, prior, target, d.deps[x], d.deps[y])
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
