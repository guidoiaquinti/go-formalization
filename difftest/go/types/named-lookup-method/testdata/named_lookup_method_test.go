package types

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func TestGoLeanNamedLookupMethod(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "box.go", `package sample
type Empty int
type Regular int
func (Regular) a() {}
func (Regular) A() {}
func (Regular) Éclair() {}
func (Regular) K() {}
type Box[T any] struct{}
func (b Box[T]) a(x T) T { return x }
func (b *Box[T]) A(x T) T { return x }
func (b Box[T]) Éclair(x T) T { return x }
func (b Box[T]) K(x T) T { return x }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(Config).Check("x", fset, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	noPkg := NewNamed(NewTypeName(token.NoPos, nil, "Local", nil), Typ[Int], []*Func{
		NewFunc(token.NoPos, nil, "_", NewSignatureType(nil, nil, nil, nil, nil, false)),
		NewFunc(token.NoPos, nil, "a", NewSignatureType(nil, nil, nil, nil, nil, false)),
	})
	var rows strings.Builder
	queryNames := []string{"a", "A", "k", "K", "K", "Éclair", "éclair", "ÉCLAIR", "Eclair", "_", "", "Unknown"}
	callers := []*Package{nil, NewPackage("", "empty"), pkg, NewPackage("x", "copy"), NewPackage("y", "sample")}
	callerCodes := []int{-1, 0, 'x', 'x', 'y'}
	for target := range 6 {
		for _, query := range queryNames {
			for caller, request := range callers {
				for fold := range 2 {
					owner, offset := int('x'), 0
					var n *Named
					var arg Type
					switch target {
					case 0:
						n = noPkg
						owner = -1
					case 1:
						n = pkg.Scope().Lookup("Empty").Type().(*Named)
					case 2:
						n = pkg.Scope().Lookup("Regular").Type().(*Named)
					default:
						origin := pkg.Scope().Lookup("Box").Type().(*Named)
						if target == 3 {
							n = origin
							break
						}
						arg = []Type{Typ[Int], Typ[String]}[target-4]
						instance, err := Instantiate(nil, origin, []Type{arg}, true)
						if err != nil {
							t.Fatal(err)
						}
						n = instance.(*Named)
						offset = 11
					}
					origin := n.Origin()
					origin.unpack()
					fmt.Fprintf(&rows, "%d %d %d %d", owner, callerCodes[caller], fold, offset)
					writeName := func(name string) {
						fmt.Fprintf(&rows, " %d", len(name))
						for _, v := range []byte(name) {
							fmt.Fprintf(&rows, " %d", v)
						}
					}
					writeName(query)
					for _, method := range origin.methods {
						writeName(method.Name())
					}
					index, method := n.lookupMethod(request, query, fold == 1)
					if method == nil {
						if index != -1 || n.inst != nil && n.inst.expandedMethods != 0 {
							t.Fatal("miss returned an index or expanded a method")
						}
						fmt.Fprintln(&rows, "|miss")
						continue
					}
					if index < 0 || index >= len(origin.methods) || method.Name() != origin.methods[index].Name() {
						t.Fatal("incorrect method identity or index")
					}
					if n.inst == nil {
						if method != origin.methods[index] {
							t.Fatal("ordinary lookup did not return the original method")
						}
					} else {
						if method == origin.methods[index] || n.inst.expandedMethods != 1 || n.methods[index] != method {
							t.Fatal("instance lookup did not expand exactly the returned method")
						}
						sig := method.Signature()
						if sig.Params().At(0).Type() != arg || sig.Results().At(0).Type() != arg {
							t.Fatal("instance lookup did not substitute the method parameter/result")
						}
						receiver := sig.Recv().Type()
						if ptr, ok := receiver.(*Pointer); ok {
							if method.Name() != "A" {
								t.Fatal("unexpected pointer receiver")
							}
							receiver = ptr.Elem()
						} else if method.Name() == "A" {
							t.Fatal("missing pointer receiver")
						}
						if receiver != n {
							t.Fatal("method receiver is not the selected instance")
						}
						againIndex, again := n.lookupMethod(request, query, fold == 1)
						if againIndex != index || again != method || n.inst.expandedMethods != 1 {
							t.Fatal("repeat lookup changed the cached selection")
						}
					}
					fmt.Fprintf(&rows, "|%d:%d\n", index, offset+index)
				}
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_LOOKUP_METHOD_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
