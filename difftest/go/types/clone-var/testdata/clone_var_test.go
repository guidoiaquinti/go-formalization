package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesCloneVar(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CLONE_VAR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	identities := make(map[any]int)
	id := func(value any) int {
		if value == nil {
			return 0
		}
		if prior, ok := identities[value]; ok {
			return prior
		}
		identities[value] = len(identities) + 1
		return identities[value]
	}
	metadata := func(v *Var) []int {
		embedded := 0
		if v.embedded {
			embedded = 1
		}
		return []int{id(v.parent), int(v.pos), id(v.pkg), id(v.name), int(v.order_), int(v.scopePos_),
			int(v.kind), embedded}
	}
	add := func(input, root *Var, replacement Type) *Var {
		t.Helper()
		if input.Origin() != root {
			t.Fatalf("fixture %v has origin %p, want %p", input, input.Origin(), root)
		}
		before := *input
		want := before
		want.typ, want.origin = replacement, root
		got := cloneVar(input, replacement)
		if got == nil || got == input || got == root || *got != want || *input != before {
			t.Fatalf("cloneVar(%v, %v) did not return a separate descriptor with the expected fields", input, replacement)
		}
		origin := 0
		if input.origin != nil {
			origin = id(input.origin)
		}
		fmt.Fprintf(rows, "%d %d %d %d", id(input), id(replacement), id(input.typ), origin)
		for _, field := range metadata(input) {
			fmt.Fprintf(rows, " %d", field)
		}
		parts := []string{strconv.Itoa(id(got.typ)), strconv.Itoa(id(got.origin))}
		for _, field := range metadata(got) {
			parts = append(parts, strconv.Itoa(field))
		}
		fmt.Fprintf(rows, "|separate:%s\n", strings.Join(parts, ","))
		return got
	}

	fs := token.NewFileSet()
	source := `package fixture
var Package int
type Embedded int
type Alias = Embedded
type S struct { Embedded; Field string }
func (r S) Method(p int) (res string) {
	local := p
	_ = local
	return ""
}
func Generic[T any](p T) (res T) { return p }
type G[T any] struct { Value T }
var Inst G[string]
`
	file, err := parser.ParseFile(fs, "variables.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := Info{Defs: make(map[*ast.Ident]Object)}
	config := Config{GoVersion: "go1.27"}
	pkg, err := config.Check("probe/clonevar", fs, []*ast.File{file}, &info)
	if err != nil {
		t.Fatal(err)
	}
	lookup := pkg.Scope().Lookup
	structure := lookup("S").Type().Underlying().(*Struct)
	method := lookup("S").Type().(*Named).Method(0).Type().(*Signature)
	generic := lookup("Generic").Type().(*Signature)
	baseField := lookup("G").Type().Underlying().(*Struct).Field(0)
	instanceField := lookup("Inst").Type().Underlying().(*Struct).Field(0)
	instantiated, err := Instantiate(nil, generic, []Type{Typ[Int]}, true)
	if err != nil {
		t.Fatal(err)
	}
	instance := instantiated.(*Signature)
	var local *Var
	ast.Inspect(file, func(node ast.Node) bool {
		if ident, ok := node.(*ast.Ident); ok && ident.Name == "local" {
			if variable, ok := info.Defs[ident].(*Var); ok {
				local = variable
			}
		}
		return true
	})
	if local == nil {
		t.Fatal("local variable fixture missing")
	}
	fixtures := []struct{ input, root *Var }{
		{lookup("Package").(*Var), lookup("Package").(*Var)},
		{structure.Field(0), structure.Field(0)}, {structure.Field(1), structure.Field(1)},
		{method.Recv(), method.Recv()}, {method.Params().At(0), method.Params().At(0)},
		{method.Results().At(0), method.Results().At(0)}, {local, local},
		{generic.Params().At(0), generic.Params().At(0)}, {generic.Results().At(0), generic.Results().At(0)},
		{baseField, baseField}, {instanceField, baseField},
		{instance.Params().At(0), generic.Params().At(0)}, {instance.Results().At(0), generic.Results().At(0)},
	}
	replacements := []Type{Typ[String], lookup("Alias").Type(), NewPointer(lookup("S").Type()), nil}
	for _, witness := range fixtures {
		for _, replacement := range append([]Type{witness.input.Type()}, replacements...) {
			copy := add(witness.input, witness.root, replacement)
			add(copy, witness.root, witness.input.Type())
		}
	}
	for _, replacement := range replacements {
		func() {
			defer func() {
				if raised := recover(); raised != nil {
					if _, ok := raised.(runtime.Error); ok {
						fmt.Fprintf(rows, "0 %d|nil pointer panic\n", id(replacement))
						return
					}
					t.Fatalf("cloneVar(nil, %v): unexpected panic %T %v", replacement, raised, raised)
				}
				t.Fatalf("cloneVar(nil, %v) returned normally", replacement)
			}()
			cloneVar(nil, replacement)
		}()
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
