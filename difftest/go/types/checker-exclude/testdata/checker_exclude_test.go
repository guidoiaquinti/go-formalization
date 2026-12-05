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

func TestGoLeanTypesCheckerExclude(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_EXCLUDE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", `package exclude
func F() {}
type T int
var I int
var M map[int]int
var X any
var C chan int
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	var diagnostics []Error
	pkg := NewPackage("probe/exclude", "exclude")
	check := NewChecker(&Config{Error: func(err error) {
		diagnostics = append(diagnostics, err.(Error))
	}}, fs, pkg, nil)
	if err := check.Files([]*ast.File{file}); err != nil {
		t.Fatal(err)
	}
	check.scope = pkg.Scope()
	check.version = go1_27
	check.usedVars = make(map[*Var]bool)
	check.usedPkgNames = make(map[*PkgName]bool)
	modeID := func(m operandMode) int {
		t.Helper()
		id, ok := map[operandMode]int{
			invalid: 0, novalue: 1, builtin: 2, typexpr: 3, constant_: 4,
			variable: 5, mapindex: 6, value: 7, commaok: 8,
		}[m]
		if !ok {
			t.Fatalf("unexpected operand mode %v", m)
		}
		return id
	}
	for _, offset := range []int{0, 2, 7} {
		for _, form := range []struct {
			source string
			mode   operandMode
		}{
			{"F()", novalue}, {"((F()))", novalue},
			{"len", builtin}, {"(cap)", builtin},
			{"int", typexpr}, {"(T)", typexpr},
			{"3", constant_}, {"I", variable}, {"M[0]", mapindex},
			{"I+1", value}, {"X.(int)", commaok}, {"<-C", commaok},
			{"nil", value}, {"true", constant_}, {"Missing", invalid},
		} {
			for mask := 0; mask < 8; mask++ {
				e, err := parser.ParseExprFrom(fs, "operand.go", strings.Repeat(" ", offset)+form.source, 0)
				if err != nil {
					t.Fatal(err)
				}
				var x operand
				check.rawExpr(nil, &x, e, nil, true)
				if x.mode() != form.mode {
					t.Fatalf("%s: setup returned mode %v, want %v", form.source, x.mode(), form.mode)
				}
				if form.mode == invalid {
					if len(diagnostics) != 1 || diagnostics[0].go116code != UndeclaredName {
						t.Fatalf("%s: invalid control produced %v", form.source, diagnostics)
					}
				} else if len(diagnostics) != 0 {
					t.Fatalf("%s: setup returned %v", form.source, diagnostics)
				}
				diagnostics = diagnostics[:0]
				check.firstErr = nil

				before := x
				noValue, builtIn, typeExpr := mask&1, (mask>>1)&1, (mask>>2)&1
				bits := uint(noValue)<<novalue | uint(builtIn)<<builtin | uint(typeExpr)<<typexpr
				check.exclude(&x, bits)
				if x.expr != before.expr || x.typ_ != before.typ_ || x.val != before.val || x.id != before.id {
					t.Fatalf("%s: exclusion changed operand metadata", form.source)
				}
				suffix := ""
				if len(diagnostics) > 1 {
					t.Fatalf("%s: exclusion produced multiple diagnostics: %v", form.source, diagnostics)
				}
				if len(diagnostics) == 1 {
					d := diagnostics[0]
					reason := ""
					switch d.go116code {
					case TooManyValues:
						if strings.HasSuffix(d.Msg, " used as value") {
							reason = "value"
						}
						if strings.HasSuffix(d.Msg, " used as value or type") {
							reason = "value-or-type"
						}
					case UncalledBuiltin:
						if strings.HasSuffix(d.Msg, " must be called") {
							reason = "builtin"
						}
					case NotAnExpr:
						if strings.HasSuffix(d.Msg, " is not an expression") {
							reason = "type"
						}
					}
					if reason == "" {
						t.Fatalf("%s: unexpected exclusion diagnostic %v", form.source, d)
					}
					suffix = fmt.Sprintf(":%s@%d", reason, fs.Position(d.Pos).Offset)
				}
				pos := fs.Position(before.Pos()).Offset
				fmt.Fprintf(rows, "%d %d %d %d %d|%d%s\n", noValue, builtIn, typeExpr,
					modeID(before.mode()), pos, modeID(x.mode()), suffix)
				diagnostics = diagnostics[:0]
				check.firstErr = nil
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
