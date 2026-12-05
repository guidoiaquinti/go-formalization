package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReviewFuncString(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "review.go", `package fixtures
type Box struct{}
func (*Box) Render(values ...int) string { return "" }
func Echo[T any](value T) T { return value }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Defs: make(map[*ast.Ident]Object)}
	var config Config
	pkg, err := config.Check("probe/review", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	wants := map[string]string{
		"Render": "func (*probe/review.Box).Render(values ...int) string",
		"Echo":   "func probe/review.Echo[T any](value T) T",
	}
	for id, obj := range info.Defs {
		if want, ok := wants[id.Name]; ok {
			got := obj.(*Func).String()
			if got != want {
				t.Fatalf("%s: got %q, want %q", id.Name, got, want)
			}
			delete(wants, id.Name)
		}
	}
	if len(wants) != 0 {
		t.Fatalf("missing definitions: %v", wants)
	}
	pending := NewFunc(1, pkg, "Pending", nil)
	pkg.Scope().Insert(pending)
	if got := pending.String(); got != "func Pending" {
		t.Fatalf("missing signature: got %q", got)
	}
	t.Log("3 cases passed; omitting signatures disagrees on two, qualifying a missing signature disagrees on one")
}
