package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strconv"
	"testing"
)

func TestGoLeanTypesCheckerContracts(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_CONTRACTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	versions := NewChecker(new(Config), token.NewFileSet(), NewPackage("probe/ver", "ver"), nil)
	for effective := -1; effective <= 27; effective++ {
		v := goVersion("")
		if effective >= 0 {
			v = asGoVersion(fmt.Sprintf("go1.%d", effective))
		}
		versions.version = v
		for required := 0; required <= 27; required++ {
			want := effective < 0 || effective >= required
			if got := versions.allowVersion(asGoVersion(fmt.Sprintf("go1.%d", required))); got != want {
				t.Fatalf("effective %d required %d: got %t want %t", effective, required, got, want)
			}
			fmt.Fprintf(rows, "0 %d %d|%t\n", effective, required, want)
		}
	}
	fset := token.NewFileSet()
	pos := fset.AddFile("arity.go", -1, 4096)
	var diagnostics []Error
	arity := NewChecker(&Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }},
		fset, NewPackage("probe/arity", "arity"), nil)
	spec := func(names, values, base int, typed bool) *ast.ValueSpec {
		s := new(ast.ValueSpec)
		for i := range names {
			s.Names = append(s.Names, &ast.Ident{Name: fmt.Sprintf("v%d", i), NamePos: pos.Pos(base + i)})
		}
		for i := range values {
			s.Values = append(s.Values, &ast.BasicLit{ValuePos: pos.Pos(base + 90 + i), Kind: token.INT, Value: strconv.Itoa(i + 1)})
		}
		if typed {
			s.Type = &ast.Ident{Name: "int", NamePos: pos.Pos(base + 40)}
		}
		return s
	}
	emit := func(names, values, mode, count int, typed bool) {
		t.Helper()
		diagnostics = diagnostics[:0]
		arity.firstErr = nil
		own := spec(names, values, 10, typed)
		var inherited *ast.ValueSpec
		initCount := -1
		if mode == 1 {
			inherited = spec(count, count, 200, false)
			initCount = count
		}
		if mode == 2 {
			inherited = own
			initCount = values
		}
		arity.arityMatch(own, inherited)
		want, msg := "ok", ""
		offset := 0
		effective := values
		if mode == 1 {
			effective = count
		}
		switch {
		case effective == 0:
			if !typed {
				want, msg, offset = "missing-type", "missing type or init expr", 10
			}
		case names < effective:
			if mode == 1 {
				want, msg, offset = "excess-inherited", "extra init expr at arity.go:1:201", 10
			} else {
				want, msg, offset = "excess-own", fmt.Sprintf("extra init expr %d", names+1), 100+names
			}
		case names > effective && (mode != 0 || effective != 1):
			want, msg, offset = "missing-init", fmt.Sprintf("missing init expr for v%d", effective), 10+effective
		}
		if want == "ok" {
			if len(diagnostics) != 0 {
				t.Fatalf("unexpected extra diagnostic %v", diagnostics)
			}
		} else {
			if len(diagnostics) != 1 || diagnostics[0].go116code != WrongAssignCount ||
				diagnostics[0].Soft || diagnostics[0].Msg != msg || pos.Offset(diagnostics[0].Pos) != offset {
				t.Fatalf("arity %d/%d mode=%d: got %v want %q at offset %d", names, effective, mode, diagnostics, msg, offset)
			}
			want += fmt.Sprintf(":%d", offset)
		}
		typePresent := 0
		if typed {
			typePresent = 1
		}
		fmt.Fprintf(rows, "1 %d %d %d %d|%s\n", names, values, initCount, typePresent, want)
	}
	for names := 1; names <= 6; names++ {
		for n := range 7 {
			emit(names, n, 0, 0, false)
			emit(names, n, 0, 0, true)
			if n > 0 {
				emit(names, 0, 1, n, false)
				emit(names, n, 2, n, false)
			}
		}
	}
	constraints := []struct{ expr, kind string }{
		{"int", "concrete"}, {"[]int", "concrete"}, {"Local", "concrete"},
		{"any", "interface"}, {"comparable", "interface"}, {"~int", "implicit"},
		{"~[]byte", "implicit"}, {"~int | string", "implicit"},
		{"interface{~int | string}", "interface"}, {"Constraint", "interface"},
	}
	for _, v := range []string{"go1.18", "go1.22", "go1.27"} {
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "decls.go", "package bound; type Local int; type Constraint interface{~int}", 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg := NewPackage("probe/bound", "bound")
		checker := NewChecker(&Config{GoVersion: v}, fs, pkg, nil)
		if err := checker.Files([]*ast.File{file}); err != nil {
			t.Fatal(err)
		}
		checker.scope = pkg.Scope()
		checker.version = asGoVersion(v)
		for i, c := range constraints {
			expr, err := parser.ParseExprFrom(fs, "constraint.go", c.expr, 0)
			if err != nil {
				t.Fatal(err)
			}
			b := checker.bound(expr)
			checker.processDelayed(0)
			kind := "concrete"
			if iface, ok := b.Underlying().(*Interface); ok {
				kind = "interface"
				if iface.IsImplicit() {
					kind = "implicit"
				}
			}
			if kind != c.kind || TypeString(b, RelativeTo(pkg)) != c.expr {
				t.Fatalf("%s constraint %q: got %s:%s want %s:%s", v, c.expr, kind, b, c.kind, c.expr)
			}
			fmt.Fprintf(rows, "2 %d|%s:%s\n", i, c.kind, c.expr)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
