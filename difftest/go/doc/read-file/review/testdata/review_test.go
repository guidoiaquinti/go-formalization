package doc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

func TestGoLeanReadFileReview(t *testing.T) {
	const input = `// Package text.
package sample
import x "one.test/pkg"
import x "two.test/pkg"
import x "one.test/pkg"
import . "three.test/dot"
import "sample.test/go-tools/v2"
// Solo documentation.
type (
	Solo int
)
// Direct documentation.
type Direct int
// BUG(owner): a note
`
	check := func(preserve bool, call func(*reader, *ast.File)) bool {
		file, err := parser.ParseFile(token.NewFileSet(), "sample.go", input, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		r := &reader{imports: make(map[string]int), importByName: make(map[string]string),
			types: make(map[string]*namedType), notes: make(map[string][]*Note)}
		if preserve {
			r.mode = PreserveAST
		}
		grouped := file.Decls[5].(*ast.GenDecl)
		direct := file.Decls[6].(*ast.GenDecl)
		spec := grouped.Specs[0].(*ast.TypeSpec)
		doc := file.Doc
		call(r, file)
		first, second := r.types["Solo"], r.types["Direct"]
		alias, hasAlias := r.importByName["x"]
		_, hasDotName := r.importByName["."]
		return first != nil && second != nil && first.decl != grouped &&
			first.decl.TokPos == spec.Pos() && first.decl.Specs[0] == spec &&
			second.decl == direct && first.doc == "Solo documentation.\n" &&
			r.doc == "Package text.\n" && (file.Doc != nil) == preserve &&
			(!preserve || file.Doc == doc) && (file.Comments != nil) == preserve &&
			hasAlias && alias == "" && r.hasDotImp && !hasDotName &&
			r.imports["three.test/dot"] == 1 && r.importByName["tools"] == "sample.test/go-tools/v2" &&
			len(r.notes["BUG"]) == 1
	}
	for _, preserve := range []bool{false, true} {
		if !check(preserve, (*reader).readFile) {
			t.Fatalf("readFile did not preserve the declaration and import projections, preserve=%t", preserve)
		}
	}
	if check(true, func(r *reader, file *ast.File) {
		file.Decls[5].(*ast.GenDecl).Lparen = token.NoPos
		r.readFile(file)
	}) {
		t.Fatal("control did not reject reusing a parenthesized singleton declaration")
	}
}
