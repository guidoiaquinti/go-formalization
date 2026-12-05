package types

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	. "internal/types/errors"
	"os"
	"strconv"
	"strings"
	"testing"
)

type cycleFixture struct {
	object Object
	name   string
}

func TestGoLeanCheckerCycleError(t *testing.T) {
	var rows strings.Builder
	record := func(fset *token.FileSet, pkg *Package, fixtures []cycleFixture, start int) {
		t.Helper()
		var diagnostics []Error
		check := NewChecker(&Config{Error: func(err error) {
			e := err.(Error)
			if e.Fset != fset || e.go116code != InvalidDeclCycle || e.Soft {
				t.Fatalf("unexpected diagnostic metadata: %+v", e)
			}
			diagnostics = append(diagnostics, e)
		}}, fset, pkg, nil)
		cycle := make([]Object, len(fixtures))
		original := make([]Type, len(fixtures))
		aliases := make([]*Alias, len(fixtures))
		fmt.Fprint(&rows, start, " ", len(fixtures))
		for i, fixture := range fixtures {
			obj, name := fixture.object, fixture.name
			cycle[i] = obj
			_, typeName := obj.(*TypeName)
			if typeName {
				if alias, ok := obj.Type().(*Alias); ok {
					aliases[i], original[i] = alias, alias.Rhs()
				}
			}
			isType, isAlias := 0, 0
			if typeName {
				isType = 1
			}
			if aliases[i] != nil {
				isAlias = 1
			}
			fmt.Fprintf(&rows, " %d %d %d %d", obj.Pos(), isType, isAlias, len([]rune(name)))
			for _, r := range name {
				fmt.Fprintf(&rows, " %d", r)
			}
		}

		check.cycleError(cycle, start)
		changed := "-"
		for i, alias := range aliases {
			if alias == nil || alias.Rhs() == original[i] {
				continue
			}
			if i != start || alias.Rhs() != Typ[Invalid] {
				t.Fatal("only the starting alias may have its RHS reset to the invalid type")
			}
			changed = strconv.Itoa(i)
		}
		fmt.Fprint(&rows, "|", changed)
		for _, e := range diagnostics {
			fmt.Fprintf(&rows, ";%d:%s", e.Pos, e.Msg)
		}
		fmt.Fprintln(&rows)
	}

	for length, patterns := 1, 3; length <= 4; length, patterns = length+1, 3*patterns {
		for kind := range patterns {
			for start := range length {
				fset := token.NewFileSet()
				file := fset.AddFile("generated.go", -1, 256)
				pkg := NewPackage("example.org/current", "current")
				nodes := make([]cycleFixture, length)
				for i, digits := 0, kind; i < length; i, digits = i+1, digits/3 {
					name := fmt.Sprintf("節%d", i)
					pos := file.Pos(11 + 29*i)
					var obj Object
					switch digits % 3 {
					case 0:
						obj = NewVar(pos, pkg, name, Typ[Int])
					case 1:
						decl := NewTypeName(pos, pkg, name, nil)
						NewNamed(decl, Typ[Int], nil)
						obj = decl
					case 2:
						decl := NewTypeName(pos, pkg, name, nil)
						NewAlias(decl, Typ[Int])
						obj = decl
					}
					nodes[i] = cycleFixture{obj, name}
				}
				record(fset, pkg, nodes, start)
			}
		}
	}
	// Reuse the declarations of an actual invalid compiler graph.
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "cycle.go", "package cycle\ntype A [1]B\ntype B [1]A\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	graph := NewPackage("example.org/cycle", "cycle")
	gotGraph := false
	NewChecker(&Config{Error: func(err error) {
		gotGraph = gotGraph || err.(Error).go116code == InvalidDeclCycle
	}}, fset, graph, nil).Files([]*ast.File{file})
	if !gotGraph {
		t.Fatal("expected a detected invalid declaration cycle")
	}
	record(fset, graph, []cycleFixture{{graph.Scope().Lookup("A"), "A"}, {graph.Scope().Lookup("B"), "B"}}, 1)

	// A resolved generic instantiation and an ambiguous imported package name
	// exercise the qualifier and type-argument formatting of cycleError.
	fset = token.NewFileSet()
	positions := fset.AddFile("qualified.go", -1, 256)
	pkg := NewPackage("example.org/current", "current")
	first := NewPackage("example.org/first", "external")
	second := NewPackage("example.org/second", "external")
	pkg.SetImports([]*Package{first, second})
	typeName := NewTypeName(positions.Pos(19), first, "Generic", nil)
	p := NewTypeParam(NewTypeName(token.NoPos, first, "Q", nil), Universe.Lookup("any").Type())
	origin := NewNamed(typeName, NewSlice(p), nil)
	origin.SetTypeParams([]*TypeParam{p})
	inst, err := Instantiate(nil, origin, []Type{Typ[Int]}, true)
	if err != nil {
		t.Fatal(err)
	}
	ref := NewTypeName(positions.Pos(31), first, "Reference", inst)
	other := NewVar(positions.Pos(55), second, "Other", Typ[Int])
	record(fset, pkg, []cycleFixture{{ref, "\"example.org/first\".Generic[int]"},
		{other, "\"example.org/second\".Other"}}, 0)

	if err := os.WriteFile(os.Getenv("GOLEAN_CHECKER_CYCLE_ERROR_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
