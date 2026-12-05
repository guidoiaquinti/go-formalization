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

func TestGoLeanTypesCloneFunc(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CLONE_FUNC"))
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
	metadata := func(f *Func) []int {
		ptrRecv, noInterface := 0, 0
		if f.hasPtrRecv_ {
			ptrRecv = 1
		}
		if f.nointerface {
			noInterface = 1
		}
		return []int{id(f.parent), int(f.pos), id(f.pkg), id(f.name), int(f.order_), int(f.scopePos_),
			ptrRecv, noInterface}
	}
	add := func(input, root *Func, replacement Type) *Func {
		t.Helper()
		if input.Origin() != root {
			t.Fatalf("fixture %v has origin %p, want %p", input, input.Origin(), root)
		}
		before := *input
		want := before
		want.typ, want.origin = replacement, root
		got := cloneFunc(input, replacement)
		if got == nil || got == input || got == root || *got != want || *input != before {
			t.Fatalf("cloneFunc(%v, %v) did not return a separate descriptor with the expected fields", input, replacement)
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
func Plain(value int) string { return "" }
func Generic[T any](p T) T { return p }
type G[T any] struct{ Value T }
func (G[T]) Method(v T) T { return v }
func (*G[T]) Pointer(v T) T { return v }
type Interface interface { Method(int) int }
var Inst G[string]
`
	file, err := parser.ParseFile(fs, "functions.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	config := Config{GoVersion: "go1.27"}
	pkg, err := config.Check("probe/clonefunc", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	lookup := pkg.Scope().Lookup
	plain := lookup("Plain").(*Func)
	generic := lookup("Generic").(*Func)
	original := lookup("G").Type().(*Named)
	instance := lookup("Inst").Type().(*Named)
	interfaceMethod := lookup("Interface").Type().Underlying().(*Interface).Method(0)
	fixtures := []struct{ input, root *Func }{
		{plain, plain}, {generic, generic}, {interfaceMethod, interfaceMethod},
	}
	for i := 0; i < original.NumMethods(); i++ {
		method := original.Method(i)
		fixtures = append(fixtures, struct{ input, root *Func }{method, method},
			struct{ input, root *Func }{instance.Method(i), method})
	}
	replacements := []Type{plain.Type(), generic.Type(), nil}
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
					t.Fatalf("cloneFunc(nil, %v): unexpected panic %T %v", replacement, raised, raised)
				}
				t.Fatalf("cloneFunc(nil, %v) returned normally", replacement)
			}()
			cloneFunc(nil, replacement)
		}()
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
