package types

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"
	"testing"
)

type implicitFixtureImporter struct{ pkg *Package }

func (i implicitFixtureImporter) Import(string) (*Package, error) { return i.pkg, nil }

func TestGoLeanCheckerRecordImplicit(t *testing.T) {
	fset := token.NewFileSet()
	pkg := NewPackage("example.org/fixture", "fixture")
	var nilField *ast.Field
	nodes := []ast.Node{
		&ast.Field{Type: ast.NewIdent("int")},
		&ast.Field{Type: ast.NewIdent("int")},
		&ast.CaseClause{Case: 10},
		nilField,
	}
	var nilVar *Var
	objects := []Object{
		NewVar(1, pkg, "x", Typ[Int]),
		NewVar(1, pkg, "x", Typ[Int]),
		NewPkgName(2, pkg, "fixture", pkg),
		nilVar,
	}

	var rows strings.Builder
	for enabled := range 2 {
		for nodeID := -1; nodeID < len(nodes); nodeID++ {
			for objID := -1; objID < len(objects); objID++ {
				for mask := range 1 << len(nodes) {
					if enabled == 0 && mask != 0 {
						continue
					}
					info := &Info{}
					if enabled == 1 {
						info.Implicits = make(map[ast.Node]Object)
						for i, n := range nodes {
							if mask&(1<<i) != 0 {
								info.Implicits[n] = objects[i]
							}
						}
					}
					check := NewChecker(&Config{}, fset, pkg, info)
					var n ast.Node
					var o Object
					if nodeID >= 0 {
						n = nodes[nodeID]
					}
					if objID >= 0 {
						o = objects[objID]
					}
					panicked := func() (panicked bool) {
						defer func() { panicked = recover() != nil }()
						check.recordImplicit(n, o)
						return false
					}()
					fmt.Fprintf(&rows, "%d %d %d %d|", enabled, nodeID, objID, mask)
					if panicked {
						rows.WriteString("panic:")
					} else {
						rows.WriteString("ok:")
					}
					if info.Implicits == nil {
						rows.WriteString("disabled\n")
						continue
					}
					values := make([]string, len(nodes))
					recognized := 0
					for i, key := range nodes {
						values[i] = "-"
						if value, ok := info.Implicits[key]; ok {
							recognized++
							for j, object := range objects {
								if value == object {
									values[i] = strconv.Itoa(j)
									break
								}
							}
							if values[i] == "-" {
								t.Fatalf("unexpected object at key %d", i)
							}
						}
					}
					if recognized != len(info.Implicits) {
						t.Fatal("unexpected key in Implicits map")
					}
					fmt.Fprintln(&rows, strings.Join(values, ","))
				}
			}
		}
	}
	testImplicitCompilerObservations(t)
	if err := os.WriteFile(os.Getenv("GOLEAN_CHECKER_RECORD_IMPLICIT_OUTPUT"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}

func testImplicitCompilerObservations(t *testing.T) {
	const code = `package fixture
import "example.org/dep"
type N int
func (N) Method(int) (string) { return dep.X }
func cases(x any) { switch v := x.(type) { case int: _ = v; default: _ = v } }
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "fixture.go", code, 0)
	if err != nil {
		t.Fatal(err)
	}
	dep := NewPackage("example.org/dep", "dep")
	dep.Scope().Insert(NewVar(token.NoPos, dep, "X", Typ[String]))
	dep.MarkComplete()
	conf := &Config{Importer: implicitFixtureImporter{dep}}
	info := &Info{Implicits: make(map[ast.Node]Object)}
	pkg, err := conf.Check("example.org/fixture", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	method := file.Decls[2].(*ast.FuncDecl)
	clauses := file.Decls[3].(*ast.FuncDecl).Body.List[0].(*ast.TypeSwitchStmt).Body.List
	sig := pkg.Scope().Lookup("N").Type().(*Named).Method(0).Type().(*Signature)
	if info.Implicits[method.Recv.List[0]] != sig.Recv() ||
		info.Implicits[method.Type.Params.List[0]] != sig.Params().At(0) ||
		info.Implicits[method.Type.Results.List[0]] != sig.Results().At(0) {
		t.Fatal("unnamed fields did not record their signature objects")
	}
	imported, ok := info.Implicits[file.Imports[0]].(*PkgName)
	if !ok || imported.Imported() != dep {
		t.Fatal("unnamed import did not record the imported package")
	}
	for i, stmt := range clauses {
		obj := info.Implicits[stmt]
		if obj == nil || obj.Name() != "v" {
			t.Fatalf("missing implicit type-switch variable for clause %d", i)
		}
		if i == 0 && obj.Type() != Typ[Int] {
			t.Fatal("single-type clause has the wrong variable type")
		}
	}
	if len(info.Implicits) != 6 {
		t.Fatalf("got %d implicit declarations, want 6", len(info.Implicits))
	}
}
