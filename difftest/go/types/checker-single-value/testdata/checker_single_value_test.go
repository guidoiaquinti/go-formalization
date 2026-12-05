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

func TestGoLeanTypesCheckerSingleValue(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CHECKER_SINGLE_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	var source strings.Builder
	source.WriteString("package fixture\ntype T int\nvar C chan int\nvar I int\nvar M map[int]int\nvar X any\n")
	source.WriteString("func F0() {}\nfunc F1() int { return 0 }\n")
	for n := 2; n <= 12; n++ {
		types, values := make([]string, n), make([]string, n)
		for i := 0; i < n; i++ {
			types[i] = []string{"int", "bool", "string"}[i%3]
			values[i] = []string{"0", "false", "\"\""}[i%3]
		}
		fmt.Fprintf(&source, "func F%d() (%s) { return %s }\n", n,
			strings.Join(types, ", "), strings.Join(values, ", "))
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "decls.go", source.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg := NewPackage("probe/single", "fixture")
	var diagnostics []Error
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
	run := func(text string, offset, expectedArity int, expectedMode operandMode) {
		t.Helper()
		e, err := parser.ParseExprFrom(fs, "operand.go", strings.Repeat(" ", offset)+text, 0)
		if err != nil {
			t.Fatal(err)
		}
		var x operand
		check.rawExpr(nil, &x, e, nil, true)
		if x.mode() != expectedMode {
			t.Fatalf("%s: setup returned mode %v, want %v", text, x.mode(), expectedMode)
		}
		if expectedMode == invalid {
			if len(diagnostics) != 1 || diagnostics[0].go116code != UndeclaredName {
				t.Fatalf("%s: invalid control produced %v", text, diagnostics)
			}
		} else if len(diagnostics) != 0 {
			t.Fatalf("%s: setup returned %v", text, diagnostics)
		}
		diagnostics = diagnostics[:0]
		check.firstErr = nil

		arity := 0
		if tuple, ok := x.typ().(*Tuple); ok {
			arity = tuple.Len()
		}
		if arity != expectedArity {
			t.Fatalf("%s: setup tuple length %d, want %d", text, arity, expectedArity)
		}
		before := x
		check.singleValue(&x)
		if x.expr != before.expr || x.typ_ != before.typ_ || x.val != before.val || x.id != before.id {
			t.Fatalf("%s: single-value check changed operand metadata", text)
		}
		suffix := ""
		if len(diagnostics) > 1 {
			t.Fatalf("%s: single-value check produced multiple diagnostics: %v", text, diagnostics)
		}
		if len(diagnostics) == 1 {
			d := diagnostics[0]
			if d.go116code != TooManyValues || !strings.HasPrefix(d.Msg, "multiple-value ") ||
				!strings.HasSuffix(d.Msg, " in single-value context") {
				t.Fatalf("%s: unexpected diagnostic %v", text, d)
			}
			suffix = fmt.Sprintf(":multiple@%d", fs.Position(d.Pos).Offset)
		}
		fmt.Fprintf(rows, "%d %d %d|%d%s\n", before.mode(), arity,
			fs.Position(before.Pos()).Offset, x.mode(), suffix)
		diagnostics = diagnostics[:0]
		check.firstErr = nil
	}
	for _, offset := range []int{0, 2, 7} {
		for n := 0; n <= 12; n++ {
			mode, arity := value, n
			if n == 0 {
				mode = novalue
			}
			if n < 2 {
				arity = 0
			}
			for depth := 0; depth < 4; depth++ {
				expr := fmt.Sprintf("%sF%d()%s", strings.Repeat("(", depth), n, strings.Repeat(")", depth))
				run(expr, offset, arity, mode)
			}
		}
		for _, form := range []struct {
			source string
			mode   operandMode
		}{
			{"len", builtin}, {"T", typexpr}, {"3", constant_}, {"I", variable},
			{"M[0]", mapindex}, {"I+1", value}, {"X.(int)", commaok}, {"<-C", commaok},
			{"nil", value}, {"Missing", invalid},
		} {
			run(form.source, offset, 0, form.mode)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
