package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesTypeNameString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_TYPE_NAME_STRING"))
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
	targetPkg := NewPackage("probe/target", "target")
	target := NewNamed(NewTypeName(1, targetPkg, "Target", nil), Typ[Int], nil)
	any := Universe.Lookup("any").Type()
	newParam := func(name string) *TypeParam {
		return NewTypeParam(NewTypeName(2, nil, name, nil), any)
	}
	type expectation struct {
		present, basic, param, alias, universeAny int
		parameters, body                          string
	}
	emit := func(obj *TypeName, name, path string, hasPackage bool, occupant int, ex expectation) {
		t.Helper()
		kind := "type "
		if ex.param == 1 {
			kind = "type parameter "
		}
		qualified := name
		if hasPackage && occupant == 1 && path != "" {
			qualified = path + "." + name
		}
		want := kind + qualified
		if ex.present == 1 && ex.basic == 0 {
			want += ex.parameters
			if ex.alias == 1 {
				want += " ="
			}
			body := ex.body
			if ex.universeAny == 1 {
				body = "interface{}"
			}
			want += " " + body
		}
		got := obj.String()
		if got != want {
			t.Fatalf("type name %q path %q flags %+v: got %q, want %q", name, path, ex, got, want)
		}
		fmt.Fprintf(rows, "1 %d %d %d %d %d %d", occupant, ex.present, ex.basic, ex.param, ex.alias, ex.universeAny)
		writeText(name, true)
		writeText(path, hasPackage)
		writeText(ex.parameters, ex.present == 1)
		writeText(ex.body, ex.present == 1)
		fmt.Fprintf(rows, "|%s\n", got)
	}
	for _, p := range []struct {
		hasPackage bool
		path       string
	}{{false, ""}, {true, ""}, {true, "probe/names"}, {true, "probe/café"}} {
		for _, name := range []string{"Number", "名前", "any"} {
			for which := range 9 {
				modes := 1
				if p.hasPackage {
					modes = 4
				}
				for mode := range modes {
					var pkg *Package
					if p.hasPackage {
						pkg = NewPackage(p.path, "ignored")
					}
					obj := NewTypeName(3, pkg, name, nil)
					var ex expectation
					switch which {
					case 1:
						obj = NewTypeName(3, pkg, name, Typ[Int])
						ex = expectation{present: 1, basic: 1, body: "int"}
					case 2:
						NewNamed(obj, NewSlice(Typ[Int]), nil)
						ex = expectation{present: 1, body: "[]int"}
					case 3:
						NewAlias(obj, target)
						ex = expectation{present: 1, alias: 1, body: "probe/target.Target"}
					case 4:
						obj = NewTypeName(3, pkg, name, target)
						ex = expectation{present: 1, alias: 1, body: "probe/target.Target"}
					case 5:
						NewTypeParam(obj, any)
						ex = expectation{present: 1, param: 1, body: "any"}
					case 6:
						obj = NewTypeName(3, pkg, name, newParam("T"))
						ex = expectation{present: 1, param: 1, alias: 1, body: "T"}
					case 7:
						param := newParam("T")
						named := NewNamed(obj, NewSlice(param), nil)
						named.SetTypeParams([]*TypeParam{param})
						ex = expectation{present: 1, parameters: "[T any]", body: "[]T"}
					case 8:
						param := newParam("T")
						alias := NewAlias(obj, NewSlice(param))
						alias.SetTypeParams([]*TypeParam{param})
						ex = expectation{present: 1, alias: 1, parameters: "[T any]", body: "[]T"}
					}
					occupant := -1
					switch mode {
					case 1:
						pkg.Scope().Insert(obj)
						occupant = 1
					case 2:
						pkg.Scope().Insert(NewTypeName(3, pkg, name, Typ[Int]))
						occupant = 2
					case 3:
						NewScope(pkg.Scope(), 1, 2, "local").Insert(obj)
					}
					emit(obj, name, p.path, p.hasPackage, occupant, ex)
				}
			}
		}
	}
	for _, w := range []struct {
		name string
		ex   expectation
	}{
		{"int", expectation{present: 1, basic: 1, body: "int"}},
		{"byte", expectation{present: 1, basic: 1, alias: 1, body: "byte"}},
		{"rune", expectation{present: 1, basic: 1, alias: 1, body: "rune"}},
		{"any", expectation{present: 1, alias: 1, universeAny: 1, body: "any"}},
		{"error", expectation{present: 1, body: "interface{Error() string}"}},
		{"comparable", expectation{present: 1, body: "interface{comparable}"}},
	} {
		emit(Universe.Lookup(w.name).(*TypeName), w.name, "", false, -1, w.ex)
	}
	emit(Unsafe.Scope().Lookup("Pointer").(*TypeName), "Pointer", "unsafe", true, 1,
		expectation{present: 1, basic: 1, body: "unsafe.Pointer"})
	func() {
		defer func() {
			if p := recover(); p != nil {
				if _, ok := p.(runtime.Error); ok {
					fmt.Fprintln(rows, "-1|panic")
					return
				}
				t.Fatalf("nil type name panicked %T %v", p, p)
			}
			t.Fatal("nil type name returned normally")
		}()
		_ = (*TypeName)(nil).String()
	}()
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
