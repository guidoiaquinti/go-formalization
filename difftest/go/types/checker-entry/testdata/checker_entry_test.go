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

func TestGoLeanTypesCheckerEntry(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_ENTRY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	newInfo := func() *Info {
		return &Info{Types: map[ast.Expr]TypeAndValue{}, Uses: map[*ast.Ident]Object{}, Defs: map[*ast.Ident]Object{}}
	}
	for n := 0; n <= 16; n++ {
		fs := token.NewFileSet()
		parseFile := func(name, src string) *ast.File {
			t.Helper()
			f, err := parser.ParseFile(fs, name, src, 0)
			if err != nil {
				t.Fatal(err)
			}
			return f
		}
		parseExpr := func(src string) ast.Expr {
			t.Helper()
			e, err := parser.ParseExprFrom(fs, "expression.go", "  "+src, 0)
			if err != nil {
				t.Fatal(err)
			}
			return e
		}
		diagnostic := func(err error, code Code, filename string, offset int) {
			t.Helper()
			e, ok := err.(Error)
			if !ok || e.go116code != code || fs.Position(e.Pos).Filename != filename || fs.Position(e.Pos).Offset != offset {
				t.Fatalf("got %v, want diagnostic %v at %s offset %d", err, code, filename, offset)
			}
		}
		source := fmt.Sprintf("package p; const X = %d; func f() { const X = %d; _ = X }", n, n+1)
		decls := parseFile("decls.go", source)
		pkg, err := new(Config).Check("probe/entry", fs, []*ast.File{decls}, nil)
		if err != nil {
			t.Fatal(err)
		}
		localPos := fs.File(decls.Pos()).Pos(strings.Index(source, "_ = X"))
		for scope := 0; scope < 4; scope++ {
			for kind, src := range []string{"X", "1+2", "true", "missing"} {
				pos, context := token.NoPos, pkg
				switch scope {
				case 0:
					context = nil
				case 2:
					pos = localPos
				}
				info := newInfo()
				prior := parseExpr("42")
				info.Types[prior] = TypeAndValue{Type: Typ[UntypedInt]}
				e := parseExpr(src)
				if scope == 3 {
					pos = e.Pos()
				}
				err := CheckExpr(fs, context, pos, e, info)
				if info.TypeOf(prior) != Typ[UntypedInt] || pkg.Scope().Lookup("X").(*Const).Val().ExactString() != fmt.Sprint(n) {
					t.Fatal("CheckExpr modified prior Info or package constant")
				}
				result := "position"
				switch {
				case scope == 3:
					if err == nil || !strings.Contains(err.Error(), "no position expression.go:1:3 found in package p") || len(info.Types) != 1 || len(info.Uses) != 0 {
						t.Fatalf("outside position: %v, %v", err, info)
					}
				case kind == 3 || (scope == 0 && kind == 0):
					diagnostic(err, UndeclaredName, "expression.go", 2)
					if info.TypeOf(e) != nil {
						t.Fatalf("undefined expression got %v", info.TypeOf(e))
					}
					result = "undefined@2"
				default:
					typ, val := Type(Typ[UntypedInt]), "3"
					if kind == 0 {
						v := n
						if scope == 2 {
							v++
						}
						val = fmt.Sprint(v)
						used, ok := info.Uses[e.(*ast.Ident)].(*Const)
						if !ok || used.Val().ExactString() != val || (used == pkg.Scope().Lookup("X")) != (scope == 1) {
							t.Fatalf("wrong resolved binding: %v", used)
						}
					} else if kind == 2 {
						typ, val = Typ[UntypedBool], "true"
					}
					got := info.Types[e]
					if err != nil || got.Type != typ || got.Value == nil || got.Value.ExactString() != val {
						t.Fatalf("got %v, %v; want %s %s", err, got, typ, val)
					}
					result = typ.String() + ":" + val
				}
				fmt.Fprintf(rows, "0 %d %d %d|%s\n", scope, kind, n, result)
			}
		}
		for mode := 0; mode < 4; mode++ {
			pkg := NewPackage("probe/files", "p")
			info := newInfo()
			var reported []error
			check := NewChecker(&Config{Error: func(err error) { reported = append(reported, err) }}, fs, pkg, info)
			first := parseFile("first.go", fmt.Sprintf("package p; const X = %d", n))
			if err := check.Files([]*ast.File{first}); err != nil {
				t.Fatal(err)
			}
			firstID := first.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Names[0]
			old := pkg.Scope().Lookup("X")
			if old == nil || info.Defs[firstID] != old {
				t.Fatal("missing initial definition")
			}
			const prefix = "package p; "
			text := prefix + "const Y = X + 1"
			var files []*ast.File
			switch mode {
			case 1:
				text = prefix + "const Bad = Missing; const Y = X + 1"
			case 2:
				text = "package other; const Y = X + 1"
			}
			if mode != 3 {
				files = []*ast.File{parseFile("next.go", text)}
			}
			err := check.Files(files)
			result := "ok"
			switch mode {
			case 1:
				diagnostic(err, UndeclaredName, "next.go", strings.Index(text, "Missing"))
				result = fmt.Sprintf("undefined@%d", strings.Index(text, "Missing"))
			case 2:
				diagnostic(err, MismatchedPkgName, "next.go", 0)
				result = "package@0"
			default:
				if err != nil {
					t.Fatal(err)
				}
			}
			if (err == nil && len(reported) != 0) || (err != nil && (len(reported) != 1 || reported[0] != err)) {
				t.Fatalf("return and callback disagree: %v %v", err, reported)
			}
			if !pkg.Complete() || pkg.Scope().Lookup("X") != old || info.Defs[firstID] != old {
				t.Fatal("Files lost completed package or prior definition")
			}
			value := "-"
			y := pkg.Scope().Lookup("Y")
			if mode < 2 {
				spec := files[0].Decls[len(files[0].Decls)-1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
				x := spec.Values[0].(*ast.BinaryExpr).X.(*ast.Ident)
				value = fmt.Sprint(n + 1)
				if y == nil || y.(*Const).Val().ExactString() != value || info.Defs[spec.Names[0]] != y || info.Uses[x] != old {
					t.Fatalf("missing new declaration or binding: %v", y)
				}
			} else if y != nil {
				t.Fatalf("unexpected declaration %v", y)
			}
			recovery := parseFile("recovery.go", "package p; const Z = X + 2")
			if err := check.Files([]*ast.File{recovery}); err != nil {
				t.Fatal(err)
			}
			z, ok := pkg.Scope().Lookup("Z").(*Const)
			if !ok || z.Val().ExactString() != fmt.Sprint(n+2) {
				t.Fatalf("failed recovery: %v", z)
			}
			fmt.Fprintf(rows, "1 %d %d|%s:%s:%d\n", mode, n, result, value, n+2)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
