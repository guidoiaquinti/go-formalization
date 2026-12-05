package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanTypesCompositeKind(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_COMPOSITE_KIND"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	add := func(typ Type, want string) {
		t.Helper()
		if typ == nil {
			t.Fatal("expected a genuine typed descriptor")
		}
		got := compositeKind(typ)
		if got != want {
			t.Fatalf("compositeKind(%T %v) = %q, want %q", typ, typ, got, want)
		}
		var code int
		switch typ.Underlying().(type) {
		case *Basic:
			code = 0
		case *Array:
			code = 1
		case *Slice:
			code = 2
		case *Struct:
			code = 3
		case *Pointer:
			code = 4
		case *Signature:
			code = 5
		case *Interface:
			code = 6
		case *Map:
			code = 7
		case *Chan:
			code = 8
		case *Tuple:
			code = 9
		case *Union:
			code = 10
		default:
			t.Fatalf("unrecognized descriptor: %T", typ.Underlying())
		}
		fmt.Fprintf(rows, "%d|kind:%s\n", code, got)
	}
	shapes := []struct{ syntax, kind string }{
		{"bool", ""}, {"string", ""}, {"int", ""}, {"[0]int", "array"},
		{"[3][]int", "array"}, {"[]int", "slice"}, {"[]map[int]string", "slice"},
		{"struct{ Field int }", "struct"}, {"*[2]int", "pointer"},
		{"func(...int) (string, bool)", "func"}, {"interface{ M() }", "interface"},
		{"map[string][]int", "map"}, {"chan<- int", "chan"}, {"<-chan int", "chan"},
		{"chan int", "chan"},
	}
	var source strings.Builder
	source.WriteString("package fixture\n")
	expected := map[string]string{"generic": "slice", "genericAlias": "slice"}
	for i, shape := range shapes {
		fmt.Fprintf(&source, "type Named%d %s\ntype Alias%d = Named%d\ntype Chain%d = Alias%d\n",
			i, shape.syntax, i, i, i, i)
		for j, spelling := range []string{
			shape.syntax, fmt.Sprintf("Named%d", i), fmt.Sprintf("Alias%d", i), fmt.Sprintf("Chain%d", i),
		} {
			value := fmt.Sprintf("v%d_%d", i, j)
			expected[value] = shape.kind
			fmt.Fprintf(&source, "var %s %s\nvar _ = %s\n", value, spelling, value)
		}
	}
	source.WriteString(`
type Buffer[T any] []T
type AliasBuffer[T any] = Buffer[T]
var generic Buffer[int]
var genericAlias AliasBuffer[string]
var _ = generic
var _ = genericAlias
func Pair() (int, string) { return 0, "" }
var _, _ = Pair()
type Constraint interface{ ~int | ~string }
func Bound[T Constraint](v T) { _ = v }
`)
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "kinds.go", source.String(), 0)
	if err != nil {
		t.Fatal(err)
	}
	info := Info{Types: make(map[ast.Expr]TypeAndValue)}
	config := Config{GoVersion: "go1.27"}
	pkg, err := config.Check("probe/kinds", fs, []*ast.File{file}, &info)
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				s, ok := spec.(*ast.ValueSpec)
				if !ok || len(s.Values) != 1 || s.Names[0].Name != "_" {
					continue
				}
				expr := s.Values[0]
				switch e := expr.(type) {
				case *ast.Ident:
					want, ok := expected[e.Name]
					if !ok {
						t.Fatalf("unexpected typed operand %s", e.Name)
					}
					add(info.TypeOf(e), want)
				case *ast.CallExpr:
					add(info.TypeOf(e), "tuple")
				default:
					t.Fatalf("unexpected operand AST %T", e)
				}
				seen++
			}
		case *ast.FuncDecl:
			if decl.Name.Name == "Bound" {
				stmt := decl.Body.List[0].(*ast.AssignStmt)
				add(info.TypeOf(stmt.Rhs[0]), "interface")
			}
		}
	}
	if seen != len(expected)+1 {
		t.Fatalf("found %d typed initializers, want %d", seen, len(expected)+1)
	}
	constraint := pkg.Scope().Lookup("Constraint").Type().Underlying().(*Interface)
	add(constraint.EmbeddedType(0), "union")
	add(Typ[Invalid], "")
	add(Typ[UntypedNil], "")
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
