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

func TestGoLeanTypesArgErrPos(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_ARG_ERR_POS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	const setup = `package fixture
func F(...int) int { return 0 }
func G[T any](T) int { return 0 }
func Tuple() (int, int) { return 0, 0 }
func Function() func(int) int { return nil }
type R struct{}
func (R) Method(...int) int { return 0 }
var xs []int
var Result = `
	fixtures := []struct {
		expr string
		bad  bool
	}{
		{"len(xs)", false}, {"(F)(1, 2)", false}, {"F(xs...)", false},
		{"G[int](1)", false}, {"R{}.Method(1)", false}, {"F(Tuple())", false},
		{"F(int('é'))", false}, {"func(x int) int { return x }(2)", false},
		{"Function()(7)", false}, {"F()", false},
		{"len()", true}, {"len(xs, xs)", true},
	}
	for _, spec := range fixtures {
		for _, prefix := range []string{"", " ", "\n\t", "\n\n"} {
			for _, padding := range []string{"", " ", " /* closing */ "} {
				fs := token.NewFileSet()
				callText := strings.TrimSuffix(spec.expr, ")") + padding + ")"
				src := setup + prefix + callText + "\n"
				parsed, err := parser.ParseFile(fs, "fixture.go", src, 0)
				if err != nil {
					t.Fatal(err)
				}
				decl := parsed.Decls[len(parsed.Decls)-1].(*ast.GenDecl)
				value := decl.Specs[0].(*ast.ValueSpec)
				call := value.Values[0].(*ast.CallExpr)
				var diagnostics []Error
				config := Config{Error: func(err error) {
					diagnostics = append(diagnostics, err.(Error))
				}}
				info := Info{Types: make(map[ast.Expr]TypeAndValue)}
				_, err = config.Check("probe/argerr", fs, []*ast.File{parsed}, &info)
				if (err != nil) != spec.bad {
					t.Fatalf("%q: type checker error = %v", callText, err)
				}
				if !spec.bad {
					if info.TypeOf(call) == nil {
						t.Fatalf("%q: call lacks a type", callText)
					}
					for _, arg := range call.Args {
						if info.TypeOf(arg) == nil {
							t.Fatalf("%q: operand lacks a type", callText)
						}
					}
				}

				wantStart := len(setup) + len(prefix)
				wantClose := wantStart + len(callText) - 1
				offset := func(pos token.Pos) int { return fs.Position(pos).Offset }
				position := argErrPos(call)
				got, ok := position.(posSpan)
				if !ok || offset(got.start) != wantStart || offset(position.Pos()) != wantClose ||
					offset(got.end) != wantClose+1 {
					t.Fatalf("%q: got %T %+v, want offsets %d:%d:%d", callText, position, position,
						wantStart, wantClose, wantClose+1)
				}
				if spec.bad {
					if len(diagnostics) != 1 || diagnostics[0].go116code != WrongArgCount ||
						diagnostics[0].Pos != got.pos || diagnostics[0].go116start != got.start ||
						diagnostics[0].go116end != got.end {
						t.Fatalf("%q: wrong builtin argument-count diagnostics: %+v", callText, diagnostics)
					}
				}
				fmt.Fprintf(rows, "%d %d|%d:%d:%d\n", offset(call.Fun.Pos()), offset(call.Rparen),
					offset(got.start), offset(got.pos), offset(got.end))
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
