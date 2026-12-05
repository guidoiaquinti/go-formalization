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

func TestGoLeanTypesDddErrPos(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_DDD_ERR_POS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	const setup = `package fixture
func F[T any](...T) int { return 0 }
func V(...int) int { return 0 }
var xs []int
var 数 []int
var bytes []byte
var Result = `
	fixtures := []struct {
		expr string
		bad  bool
	}{
		{"append(xs, 数...)", false}, {"append(bytes, \"é\"...)", false},
		{"F[int](xs...)", false}, {"V(0)", false}, {"len(xs)", false}, {"V()", false},
		{"len(xs...)", true}, {"cap(xs...)", true}, {"copy(xs, xs...)", true},
		{"max(xs...)", true},
	}
	for _, spec := range fixtures {
		for _, prefix := range []string{"", " ", "\n\t", "\n\n"} {
			for _, padding := range []string{"", " ", " /* ellipsis */ "} {
				fs := token.NewFileSet()
				callText := strings.ReplaceAll(spec.expr, "...", padding+"...")
				parsed, err := parser.ParseFile(fs, "fixture.go", setup+prefix+callText+"\n", 0)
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
				_, err = config.Check("probe/ddd", fs, []*ast.File{parsed}, &info)
				if (err != nil) != spec.bad {
					t.Fatalf("%q: type checker error = %v", callText, err)
				}
				for _, operand := range call.Args {
					if info.TypeOf(operand) == nil {
						t.Fatalf("%q: operand lacks a type", callText)
					}
				}

				want := token.NoPos
				if index := strings.Index(callText, "..."); index >= 0 {
					want = fs.File(call.Pos()).Pos(len(setup) + len(prefix) + index)
				}
				position := dddErrPos(call)
				if _, ok := position.(atPos); !ok || position.Pos() != want {
					t.Fatalf("%q: positioner = %T %d, want atPos %d", callText, position, position.Pos(), want)
				}
				got := spanOf(position)
				if got != (posSpan{want, want, want}) {
					t.Fatalf("%q: point span = %+v, want %d", callText, got, want)
				}
				if spec.bad {
					if len(diagnostics) != 1 || diagnostics[0].go116code != InvalidDotDotDot ||
						diagnostics[0].Pos != got.pos || diagnostics[0].go116start != got.start ||
						diagnostics[0].go116end != got.end {
						t.Fatalf("%q: wrong builtin ellipsis diagnostics: %+v", callText, diagnostics)
					}
				}
				fmt.Fprintf(rows, "%d|%d:%d:%d\n", call.Ellipsis, got.start, got.pos, got.end)
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
