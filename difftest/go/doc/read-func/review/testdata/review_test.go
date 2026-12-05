package doc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReadFuncReview(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "p.go", `package p
// Factory comment.
func Factory() ([]*T, error) { return nil, nil }
func Identity[P any]() P { panic("unused") }
func Ambiguous() (U, V) { panic("unused") }
// Method comment.
func (*T) Method() {}
`, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	r := &reader{types: map[string]*namedType{}, funcs: make(methodSet)}
	for _, decl := range file.Decls {
		r.readFunc(decl.(*ast.FuncDecl))
	}
	factory := file.Decls[0].(*ast.FuncDecl)
	if got := r.types["T"]; got == nil || got.funcs["Factory"] == nil ||
		got.funcs["Factory"].Decl != factory || got.funcs["Factory"].Doc != "Factory comment.\n" ||
		got.methods["Method"] == nil || got.methods["Method"].Recv != "*T" || r.funcs["Factory"] != nil {
		t.Fatalf("factory or method was not associated with T: %+v", got)
	}
	if factory.Body != nil || factory.Doc != nil ||
		r.types["P"] != nil || r.funcs["Identity"] == nil ||
		r.types["U"] == nil || r.types["V"] == nil || r.funcs["Ambiguous"] == nil {
		t.Fatal("body/doc consumption or result selection differed")
	}
}
