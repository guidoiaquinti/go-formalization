package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"strings"
	"testing"
)

func TestGoLeanArgErrPosReview(t *testing.T) {
	const callText = `
// textual closing parentheses: )))
	(F[名前] /* ) */)(G("nested )"), /* ) */ 1) /* trailing ) */
`
	const source = `package fixture
var _ = len(
	[]int{int('é')},
	/* fake closing parenthesis ) */ []int{1},
) // builtin closing
`
	for _, fixture := range []struct {
		name, input, start, close string
		builtinDiagnostic         bool
	}{
		{"generic callee with comments", callText, "(F[名前]", ") /* trailing", false},
		{"checker builtin wrong arity", source, "len(", ") // builtin closing", true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			fset := token.NewFileSet()
			fset.AddFile("previous.go", -1, 67)
			var call *ast.CallExpr
			var diagnostics []Error
			if fixture.builtinDiagnostic {
				file, err := parser.ParseFile(fset, "builtin.go", fixture.input, 0)
				if err != nil {
					t.Fatal(err)
				}
				decl := file.Decls[0].(*ast.GenDecl)
				call = decl.Specs[0].(*ast.ValueSpec).Values[0].(*ast.CallExpr)
				config := Config{Error: func(err error) { diagnostics = append(diagnostics, err.(Error)) }}
				if _, err := config.Check("probe/argerr", fset, []*ast.File{file}, nil); err == nil {
					t.Fatal("expected builtin arity error")
				}
			} else {
				expr, err := parser.ParseExprFrom(fset, "expression.go", fixture.input, 0)
				if err != nil {
					t.Fatal(err)
				}
				call = expr.(*ast.CallExpr)
			}
			start, close := strings.Index(fixture.input, fixture.start), strings.Index(fixture.input, fixture.close)
			want := [3]int{start, close, close + 1}
			offset := func(pos token.Pos) int { return fset.Position(pos).Offset }
			span, ok := argErrPos(call).(posSpan)
			if !ok {
				t.Fatal("expected a full diagnostic span")
			}
			if got := [3]int{offset(span.start), offset(span.Pos()), offset(span.end)}; got != want {
				t.Fatalf("span = %v, want byte offsets %v", got, want)
			}

			if fixture.builtinDiagnostic {
				if len(diagnostics) != 1 || diagnostics[0].go116code != WrongArgCount {
					t.Fatalf("expected one WrongArgCount diagnostic, got %+v", diagnostics)
				}
				d := diagnostics[0]
				if got := [3]int{offset(d.go116start), offset(d.Pos), offset(d.go116end)}; got != want {
					t.Fatalf("checker diagnostic span = %v, want %v", got, want)
				}
			}
			alternatives := [][3]int{
				{start, offset(call.Lparen), close + 1},
				{start, offset(call.Args[len(call.Args)-1].End()) - 1, close + 1},
				{start, close, close},
			}
			for i, alternative := range alternatives {
				if alternative == want {
					t.Errorf("control accepted span mutation %d", i)
				}
			}
		})
	}
}
