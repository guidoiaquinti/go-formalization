package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanNamedMethodsIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanNamedMethods)
	t.Run("instanceSubstitutionAndEarlyStop", func(t *testing.T) {
		fs := token.NewFileSet()
		source, err := parser.ParseFile(fs, "instance.go", `package p
type Box[T any] struct{}
func (b Box[T]) First(x T) T { return x }
func (b Box[T]) Second(x []T) []T { return x }
`, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := new(Config).Check("p", fs, []*ast.File{source}, nil)
		if err != nil {
			t.Fatal(err)
		}
		origin := pkg.Scope().Lookup("Box").Type().(*Named)
		value, err := Instantiate(nil, origin, []Type{Typ[Int]}, true)
		if err != nil {
			t.Fatal(err)
		}
		instance := value.(*Named)
		if instance.inst.expandedMethods != 0 || instance.NumMethods() != 2 {
			t.Fatal("instance initially has the wrong count or expanded methods")
		}
		seen := 0
		var first *Func
		for m := range instance.Methods() {
			first = m
			seen++
			break
		}
		if seen != 1 || first == nil || first.Name() != "First" || first == origin.Method(0) ||
			instance.inst.expandedMethods != 1 || instance.inst.ctxt == nil {
			t.Fatal("first early-stopped iteration expanded methods other than First")
		}
		sig := first.Signature()
		if sig.Recv().Type() != instance || sig.Params().At(0).Type() != Typ[Int] ||
			sig.Results().At(0).Type() != Typ[Int] || sig.RecvTypeParams().Len() != 0 {
			t.Fatalf("unexpected substituted first signature %v", sig)
		}
		var methods []*Func
		for method := range instance.Methods() {
			methods = append(methods, method)
		}
		if len(methods) != 2 || methods[0] != first || methods[1].Name() != "Second" ||
			instance.inst.expandedMethods != 2 || instance.inst.ctxt != nil {
			t.Fatal("full iteration did not reuse the first pointer and finish the remaining method")
		}
		sig = methods[1].Signature()
		if sig.Recv().Type() != instance || !Identical(sig.Params().At(0).Type(), NewSlice(Typ[Int])) ||
			!Identical(sig.Results().At(0).Type(), NewSlice(Typ[Int])) {
			t.Fatalf("unexpected substituted second signature %v", sig)
		}
	})
}
