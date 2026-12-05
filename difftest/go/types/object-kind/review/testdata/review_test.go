package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReviewObjectKind(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "review.go", `package p
type R struct{ Field int }
type Alias = R
type Box[T any] struct{ Data T }
var Global R
func (recv *R) Method(param int) (result int) {
    local := param
    return local
}
func Plain() {}
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Defs: make(map[*ast.Ident]Object)}
	var config Config
	if _, err := config.Check("probe/review", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"R": "defined type", "Alias": "type alias", "T": "type parameter",
		"Global": "package-level variable", "recv": "receiver", "param": "parameter",
		"result": "result variable", "local": "local variable", "Field": "struct field",
		"Method": "method", "Plain": "function",
	}
	count := len(want)
	for id, obj := range info.Defs {
		if category, ok := want[id.Name]; ok {
			if got := objectKind(obj); got != category {
				t.Fatalf("%s: got %q, want %q", id.Name, got, category)
			}
			delete(want, id.Name)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing definitions: %v", want)
	}
	t.Logf("%d checked declarations passed; conflating result and parameter or method and function changes a category", count)
}
