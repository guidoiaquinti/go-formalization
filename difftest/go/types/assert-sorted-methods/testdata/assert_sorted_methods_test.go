package types

import (
	"bufio"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"testing"
)

func TestGoLeanTypesAssertSortedMethods(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_ASSERT_SORTED_METHODS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	const source = `package fixture
type T struct{}
func (T) A() {}
func (T) a() {}
`
	methods := make([]*Func, 0, 4)
	ids := make(map[*Func]int)
	for _, path := range []string{"example.org/first", "example.org/second"} {
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "methods.go", source, 0)
		if err != nil {
			t.Fatal(err)
		}
		config := Config{}
		pkg, err := config.Check(path, fs, []*ast.File{file}, nil)
		if err != nil {
			t.Fatal(err)
		}
		named := pkg.Scope().Lookup("T").Type().(*Named)
		if named.NumMethods() != 2 {
			t.Fatalf("package %q produced %d methods, want 2", path, named.NumMethods())
		}
		for i := 0; i < named.NumMethods(); i++ {
			method := named.Method(i)
			methods = append(methods, method)
			ids[method] = len(methods)
		}
	}
	add := func(input []*Func) {
		t.Helper()
		before := slices.Clone(input)
		observed := func() (raised any) {
			defer func() { raised = recover() }()
			assertSortedMethods(input)
			return nil
		}()
		const want = "assertSortedMethods called outside debug mode"
		if msg, ok := observed.(string); !ok || msg != want {
			t.Fatalf("assertSortedMethods(%v) panic = %T %v, want %q", input, observed, observed, want)
		}
		if !slices.Equal(input, before) {
			t.Fatalf("assertSortedMethods changed the method list: %v, want %v", input, before)
		}
		fmt.Fprintf(rows, "%d", len(input))
		for _, method := range input {
			fmt.Fprintf(rows, " %d", ids[method])
		}
		fmt.Fprintf(rows, "|%s\n", observed)
	}
	add(nil)
	add([]*Func{})
	for _, method := range methods {
		add([]*Func{method})
		add([]*Func{method, method})
	}
	var permutations func(int)
	permutations = func(start int) {
		if start == len(methods) {
			add(methods)
			return
		}
		for i := start; i < len(methods); i++ {
			methods[start], methods[i] = methods[i], methods[start]
			permutations(start + 1)
			methods[start], methods[i] = methods[i], methods[start]
		}
	}
	permutations(0)
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
