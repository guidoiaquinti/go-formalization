package types

import (
	"bufio"
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"strconv"
	"testing"
)

func TestGoLeanTypesCompareFunc(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_COMPARE_FUNC"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	type fixture struct {
		fn       *Func
		exported bool
	}
	functions := []fixture{{}}
	const definitions = `
func A(int) {}
func Along() {}
func Z() {}
func a() {}
func ab() {}
func z() {}
func Ω() {}
func ω() {}
type R struct{}
func (R) A() {}
func (R) a() {}
`
	for _, packageSpec := range []struct{ path, name string }{
		{"z/pkg", "alpha"}, {"a/pkg", "zeta"}, {"same/pkg", "one"},
		{"same/pkg", "two"}, {"a/pkg/例", "unicode"}, {"z/\xff", "raw"},
	} {
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "functions.go", "package "+packageSpec.name+"\n"+definitions, 0)
		if err != nil {
			t.Fatal(err)
		}
		config := Config{}
		info := Info{Defs: make(map[*ast.Ident]Object)}
		pkg, err := config.Check(packageSpec.path, fs, []*ast.File{file}, &info)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			if fnDecl, ok := decl.(*ast.FuncDecl); ok {
				fn, ok := info.Defs[fnDecl.Name].(*Func)
				if !ok || fn.Pkg() != pkg {
					t.Fatalf("%q: function %q has no checked descriptor in the expected package", packageSpec.path, fnDecl.Name)
				}
				var exported bool
				switch fnDecl.Name.Name {
				case "A", "Along", "Z", "Ω":
					exported = true
				}
				if fn.Exported() != exported {
					t.Fatalf("%q: wrong export classification", fn.Name())
				}
				functions = append(functions, fixture{fn, exported})
			}
		}
	}
	key := func(f fixture) [3]string {
		scope, path := "0", ""
		if !f.exported {
			scope, path = "1", f.fn.Pkg().Path()
		}
		return [3]string{scope, f.fn.Name(), path}
	}
	wire := func(id int, f fixture) {
		if f.fn == nil {
			fmt.Fprint(rows, "0 0 0 0")
			return
		}
		name, path := f.fn.Name(), f.fn.Pkg().Path()
		exported := 0
		if f.exported {
			exported = 1
		}
		fmt.Fprintf(rows, "%d %d %d %d", id, exported, len(name), len(path))
		for _, s := range []string{name, path} {
			for i := range len(s) {
				fmt.Fprintf(rows, " %d", s[i])
			}
		}
	}
	for i, a := range functions {
		for j, b := range functions {
			want := "nil receiver panic"
			if a.fn != nil && b.fn != nil {
				left, right := key(a), key(b)
				result := 0
				for field := range left {
					if result = cmp.Compare(left[field], right[field]); result != 0 {
						break
					}
				}
				want = strconv.Itoa(result)
			}
			var got string
			func() {
				defer func() {
					if raised := recover(); raised != nil {
						if _, ok := raised.(runtime.Error); !ok {
							t.Fatalf("unexpected compareFunc panic: %T %v", raised, raised)
						}
						got = "nil receiver panic"
					}
				}()
				got = strconv.Itoa(compareFunc(a.fn, b.fn))
			}()
			if got != want {
				t.Fatalf("compareFunc(%d, %d) = %q, want %q", i, j, got, want)
			}
			wire(i, a)
			fmt.Fprint(rows, " ")
			wire(j, b)
			fmt.Fprintf(rows, "|%s\n", got)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
