package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReviewNamedLookupMethod(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "box.go", `package box
type Box[T any] struct{}
func (b Box[T]) a(x T) T { return x }
func (b Box[T]) A(x T) T { return x }
func (b Box[T]) K(x T) T { return x }
func (b Box[T]) K(x T) T { return x }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(Config).Check("x", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	origin := pkg.Scope().Lookup("Box").Type().(*Named)
	samePath := NewPackage("x", "other")
	foreign := NewPackage("y", "box")
	for _, c := range []struct {
		request *Package
		name    string
		fold    bool
		want    int
	}{
		{samePath, "a", false, 0},
		{foreign, "a", false, -1},
		{foreign, "A", false, 1},
		{foreign, "a", true, 0},
		{foreign, "k", true, 2},
		{foreign, "K", false, 3},
		{foreign, "_", true, -1},
	} {
		instance, err := Instantiate(nil, origin, []Type{Typ[Uint16]}, true)
		if err != nil {
			t.Fatal(err)
		}
		n := instance.(*Named)
		index, fn := n.lookupMethod(c.request, c.name, c.fold)
		if index != c.want {
			t.Fatalf("lookupMethod(%s, %q, %t) index = %d, want %d", c.request.Path(), c.name, c.fold, index, c.want)
		}
		if c.want < 0 {
			if fn != nil || n.inst.expandedMethods != 0 {
				t.Fatalf("missing method %q modified the instance", c.name)
			}
			continue
		}
		if fn == nil || fn == origin.Method(index) || n.inst.expandedMethods != 1 ||
			fn.Signature().Recv().Type() != n || fn.Signature().Params().At(0).Type() != Typ[Uint16] {
			t.Fatalf("lookup for %q returned incorrect instance method or expanded the wrong count", c.name)
		}
		if againIndex, again := n.lookupMethod(c.request, c.name, c.fold); againIndex != index || again != fn || n.inst.expandedMethods != 1 {
			t.Fatalf("repeat lookup for %q changed the selected method", c.name)
		}
	}
}
