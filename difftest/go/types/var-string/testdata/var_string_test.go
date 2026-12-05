package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesVarString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_VAR_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	writeText := func(text string, present bool) {
		if !present {
			fmt.Fprint(rows, " -1")
			return
		}
		points := []rune(text)
		fmt.Fprintf(rows, " %d", len(points))
		for _, point := range points {
			fmt.Fprintf(rows, " %d", point)
		}
	}
	typePkg := NewPackage("probe/type-scope", "typeScope")
	named := NewNamed(NewTypeName(1, typePkg, "Number", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(2, typePkg, "AliasNumber", nil), named)
	for _, p := range []struct {
		hasPackage bool
		path       string
	}{{false, ""}, {true, ""}, {true, "probe/var-scope"}, {true, "probe/café"}} {
		for _, name := range []string{"Field", "lower", "名前", "any"} {
			for _, w := range []struct {
				typ  Type
				text string
			}{
				{nil, ""}, {Typ[Int], "int"}, {Typ[UntypedInt], "untyped int"}, {NewPointer(Typ[String]), "*string"},
				{named, "probe/type-scope.Number"}, {alias, "probe/type-scope.AliasNumber"},
			} {
				for _, kind := range []VarKind{PackageVar, LocalVar, RecvVar, ParamVar, ResultVar, FieldVar} {
					modes := 1
					if p.hasPackage {
						modes = 4
					}
					for mode := range modes {
						var pkg *Package
						if p.hasPackage {
							pkg = NewPackage(p.path, "varScope")
						}
						var obj *Var
						if kind == FieldVar {
							obj = NewField(3, pkg, name, w.typ, false)
						} else {
							obj = NewVar(3, pkg, name, w.typ)
							obj.SetKind(kind)
						}
						occupant := -1
						qualified := name
						switch mode {
						case 1:
							pkg.Scope().Insert(obj)
							occupant = 1
							if p.path != "" {
								qualified = p.path + "." + name
							}
						case 2:
							pkg.Scope().Insert(NewVar(3, pkg, name, w.typ))
							occupant = 2
						case 3:
							NewScope(pkg.Scope(), 1, 2, "local").Insert(obj)
						}
						prefix := "var "
						field := 0
						if kind == FieldVar {
							prefix = "field "
							field = 1
						}
						want := prefix + qualified
						if w.typ != nil {
							want += " " + w.text
						}
						got := obj.String()
						if got != want {
							t.Fatalf("variable %q path %q kind %v membership %d: got %q, want %q", name, p.path, kind, mode, got, want)
						}
						fmt.Fprintf(rows, "1 %d %d", occupant, field)
						writeText(name, true)
						writeText(p.path, p.hasPackage)
						writeText(w.text, w.typ != nil)
						fmt.Fprintf(rows, "|%s\n", got)
					}
				}
			}
		}
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(runtime.Error); ok {
					fmt.Fprintln(rows, "-1|panic")
					return
				}
				t.Fatalf("nil variable panicked %T %v", p, p)
			}
			t.Fatal("nil variable returned normally")
		}()
		_ = (*Var)(nil).String()
	}()
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
