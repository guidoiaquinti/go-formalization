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

func TestGoLeanTypesCheckerAssignment(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_ASSIGNMENT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/assignment", "assignment")
	file, err := parser.ParseFile(fs, "decls.go", "package assignment; var U uint8; var I int", 0)
	if err != nil {
		t.Fatal(err)
	}
	check := NewChecker(&Config{GoVersion: "go1.27", Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}, fs, pkg, nil)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	check.version = go1_27
	parse := func(s string) ast.Expr {
		e, err := parser.ParseExprFrom(fs, "assignment.go", s, 0)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	observe := func(code Code, reason string, offset int) {
		t.Helper()
		if code == 0 {
			if len(diagnostics) != 0 {
				t.Fatalf("unexpected diagnostics: %v", diagnostics)
			}
		} else if len(diagnostics) != 1 || diagnostics[0].go116code != code || fs.Position(diagnostics[0].Pos).Offset != offset || !strings.Contains(diagnostics[0].Msg, reason) {
			t.Fatalf("got %v, want diagnostic (%v, %q, %d)", diagnostics, code, reason, offset)
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	for op := 0; op < 2; op++ {
		for kind := 0; kind < 5; kind++ {
			if op == 0 && kind == 4 {
				continue
			}
			for n := -1; n <= 256; n++ {
				rhs := []string{fmt.Sprint(n), fmt.Sprintf("%d.5", n), "true", "false", "I"}[kind]
				expr := parse(rhs)
				var x operand
				check.expr(nil, &x, expr)
				if op == 0 {
					check.convertUntyped(&x, Typ[Uint8])
				} else {
					check.assignVar(parse("U"), expr, &x, "assignment")
				}
				code, reason, result := Code(0), "", fmt.Sprintf("uint8:%d", n)
				switch {
				case kind == 0 && (n < 0 || n > 255):
					code, reason, result = NumericOverflow, "overflows", "overflow@0"
				case kind == 1:
					code, reason, result = TruncatedFloat, "truncated", "truncated@0"
				case kind >= 2:
					code, reason, result = InvalidConstVal, "cannot convert", "conversion@0"
					if op == 1 {
						code, reason, result = IncompatibleAssign, "cannot use", "assignment@0"
					}
				}
				observe(code, reason, 0)
				if code == 0 {
					if x.mode() != constant_ || x.typ() != Typ[Uint8] || x.val.ExactString() != fmt.Sprint(n) {
						t.Fatalf("%q: got %v, want %s", rhs, x, result)
					}
				} else if x.isValid() {
					t.Fatalf("%q: diagnostic left a valid operand %v", rhs, x)
				}
				fmt.Fprintf(rows, "%d %d %d|%s\n", op, kind, n, result)
				// Boolean and variable profiles have fixed expressions.
				if kind >= 2 {
					break
				}
			}
		}
	}
	for kind := 0; kind < 3; kind++ {
		rhs := []ast.Expr{parse("  (f())")}
		if kind == 1 {
			rhs[0] = parse("  1")
		}
		if kind == 2 {
			rhs = append(rhs, parse("  1"))
		}
		for l := 0; l <= 8; l++ {
			for r := 0; r <= 8; r++ {
				if l == r {
					continue
				}
				check.assignError(rhs, l, r)
				variable, value := "variables", "values"
				if l == 1 {
					variable = "variable"
				}
				if r == 1 {
					value = "value"
				}
				returns := ""
				if kind == 0 {
					returns = "f returns "
				}
				want := fmt.Sprintf("assignment mismatch: %d %s but %s%d %s", l, variable, returns, r, value)
				if len(diagnostics) != 1 || diagnostics[0].Msg != want {
					t.Fatalf("got %v, want %q", diagnostics, want)
				}
				observe(WrongAssignCount, want, 2)
				fmt.Fprintf(rows, "2 %d %d %d|%s@2\n", kind, l, r, want)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
