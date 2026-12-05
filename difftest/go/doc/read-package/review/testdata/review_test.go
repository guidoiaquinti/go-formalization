package doc

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"testing"
)

func TestGoLeanReadPackageReview(t *testing.T) {
	check := func(call func(*reader, *ast.Package, Mode)) bool {
		fset := token.NewFileSet()
		parse := func(name, text string) *ast.File {
			t.Helper()
			f, err := parser.ParseFile(fset, name, text, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			return f
		}
		z := parse("z.go", `// Z documentation.
package sample
import x "two.test/pkg"
func ExportedFn() {}
`)
		a := parse("a.go", `// A documentation.
package sample
import x "one.test/pkg"
type Exported int
type hidden int
func hiddenFn() {}
`)
		files := &ast.Package{Files: map[string]*ast.File{"z.go": z, "a.go": a}}
		r := &reader{
			doc:          "prior",
			imports:      map[string]int{"prior": 5},
			importByName: map[string]string{"prior": "prior"},
			types:        map[string]*namedType{"Stale": {}},
			funcs:        methodSet{"Stale": {}},
			notes:        map[string][]*Note{"STALE": {{Body: "old"}}},
		}
		call(r, files, PreserveAST)
		_, ambiguous := r.importByName["x"]
		return slices.Equal(r.filenames, []string{"a.go", "z.go"}) &&
			r.doc == "prior\nA documentation.\n\nZ documentation.\n" &&
			len(r.imports) == 2 && r.imports["one.test/pkg"] == 1 && r.imports["two.test/pkg"] == 1 &&
			len(r.importByName) == 0 && !ambiguous &&
			len(r.types) == 1 && r.types["Exported"] != nil &&
			len(r.funcs) == 1 && r.funcs["ExportedFn"] != nil &&
			len(r.notes) == 0 && a.Doc != nil && z.Doc != nil
	}
	if !check((*reader).readPackage) {
		t.Fatal("reader did not sort first-pass files, reset indices, filter exports, and discard ambiguous aliases")
	}
	if check(func(r *reader, p *ast.Package, mode Mode) { r.readPackage(p, mode|AllDecls) }) {
		t.Fatal("control did not reject skipping export filtering")
	}
}
