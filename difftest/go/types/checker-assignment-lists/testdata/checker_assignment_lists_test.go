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

func TestGoLeanTypesCheckerAssignmentLists(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_ASSIGNMENT_LISTS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	var diagnostics []Error
	pkg := NewPackage("probe/lists", "lists")
	file, err := parser.ParseFile(fs, "decls.go", `package lists
 var U uint8
 var I int
 var B bool
 var A any
 func pair() (int,bool) { return 0,false }
 type T struct{}
 func (T) M() int {return 0}
 func (*T) N() {}
 type Wrong struct{}
 func (Wrong) M() bool {return false}
 type IM interface {M() int}
 type IN interface {N()}
 type IMN interface {M() int; N()}
 `, 0)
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
	for dst, target := range []Type{Typ[Uint8], pkg.Scope().Lookup("A").Type(), nil} {
		for n := -1; n <= 256; n++ {
			expression := parse("  " + fmt.Sprint(n))
			var x operand
			check.expr(nil, &x, expression)
			check.assignment(&x, target, "fixture assignment")
			result, wantType := fmt.Sprintf("int:%d", n), Type(Typ[Int])
			if dst == 0 {
				result, wantType = fmt.Sprintf("uint8:%d", n), Typ[Uint8]
			}
			if dst == 0 && (n < 0 || n > 255) {
				observe(NumericOverflow, "fixture assignment (overflows)", 2)
				if x.isValid() {
					t.Fatalf("overflow left valid operand %v", x)
				}
				result = "overflow@2"
			} else {
				observe(0, "", 0)
				if x.mode() != constant_ || x.typ() != wantType || x.val.ExactString() != fmt.Sprint(n) {
					t.Fatalf("assignment got %v, want %s", x, result)
				}
			}
			fmt.Fprintf(rows, "0 %d %d|%s\n", dst, n, result)
		}
		for kind, src := range []string{"I", "nil"} {
			expression := parse("  " + src)
			var x operand
			check.expr(nil, &x, expression)
			check.assignment(&x, target, "fixture assignment")
			result := "int"
			switch {
			case dst == 0:
				observe(IncompatibleAssign, "fixture assignment", 2)
				result = "assignment@2"
			case dst == 2 && kind == 1:
				observe(UntypedNilUse, "fixture assignment", 2)
				result = "nil-use@2"
			default:
				observe(0, "", 0)
				want := Type(Typ[Int])
				if kind == 1 {
					want = Typ[UntypedNil]
					result = "nil"
				}
				if !x.isValid() || x.typ() != want {
					t.Fatalf("assignment got %v, want %s", x, result)
				}
			}
			if strings.Contains(result, "@") && x.isValid() {
				t.Fatalf("diagnostic kept valid operand %v", x)
			}
			fmt.Fprintf(rows, "1 %d %d|%s\n", dst, kind, result)
		}
	}
	for lhs, names := range [][]string{{"I"}, {"I", "B"}, {"I", "B", "I"}, {"U", "B"}} {
		for rhs, texts := range [][]string{{"pair()"}, {"1", "true"}, {"1", "true", "2"}} {
			var left, right []ast.Expr
			for _, name := range names {
				left = append(left, parse(name))
			}
			for _, s := range texts {
				right = append(right, parse("  "+s))
			}
			check.assignVars(left, right)
			count := len(right)
			if rhs == 0 {
				count = 2
			}
			result := "ok"
			if count != len(left) {
				reason := "assignment mismatch:"
				if rhs == 0 {
					reason = "pair returns 2 values"
				}
				observe(WrongAssignCount, reason, 2)
				result = "arity@2"
			} else if lhs == 3 && rhs == 0 {
				observe(IncompatibleAssign, "multiple assignment", 2)
				result = "assignment@2"
			} else {
				observe(0, "", 0)
			}
			fmt.Fprintf(rows, "2 %d %d|%s\n", lhs, rhs, result)
		}
	}
	types := func(name string) Type { return pkg.Scope().Lookup(name).Type() }
	for src, name := range []string{"A", "IM", "IN", "IMN"} {
		for dst, target := range []Type{types("T"), NewPointer(types("T")), types("Wrong"), types("IN")} {
			var cause string
			got := check.assertableTo(types(name), target, &cause)
			want := dst == 3 || src == 0 || dst == 1 || (dst == 0 && src == 1)
			if got != want || (want && cause != "") || (!want && cause == "") {
				t.Fatalf("%s to %s: got %v (%s), want %v", name, target, got, cause, want)
			}
			fmt.Fprintf(rows, "3 %d %d|%t\n", src, dst, got)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
