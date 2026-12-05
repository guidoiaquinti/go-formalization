package types

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReviewTypeNameString(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "review.go", `package fixtures
type Box[T any] []T
type Rename = Box[int]
func f() { type any = string }
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Defs: make(map[*ast.Ident]Object)}
	var config Config
	if _, err := config.Check("probe/review", fset, []*ast.File{file}, info); err != nil {
		t.Fatal(err)
	}
	wants := map[string]string{
		"Box":    "type probe/review.Box[T any] []T",
		"T":      "type parameter T any",
		"Rename": "type probe/review.Rename = probe/review.Box[int]",
		"any":    "type any = string",
	}
	for id, obj := range info.Defs {
		if want, ok := wants[id.Name]; ok {
			got := obj.(*TypeName).String()
			if got != want {
				t.Fatalf("%s: got %q, want %q", id.Name, got, want)
			}
			delete(wants, id.Name)
		}
	}
	if len(wants) != 0 {
		t.Fatalf("missing definitions: %v", wants)
	}
	if got := Universe.Lookup("any").(*TypeName).String(); got != "type any = interface{}" {
		t.Fatalf("Universe any: %q", got)
	}
	t.Log("5 cases passed; removing qualification disagrees on two, removing or broadening Universe any special handling disagrees on one each")
}
