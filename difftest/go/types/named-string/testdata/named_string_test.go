package types

import (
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

type namedStringGroup struct {
	names []string
	bound string
}

func observeNamedString(named *Named) (out string) {
	defer func() {
		if failure := recover(); failure != nil {
			if _, ok := failure.(runtime.Error); !ok {
				panic(failure)
			}
			out = "panic"
		}
	}()
	text := named.String()
	bytes := make([]string, len(text))
	for i := range len(text) {
		bytes[i] = strconv.Itoa(int(text[i]))
	}
	return strings.Join(bytes, ",")
}

func TestGoLeanNamedString(t *testing.T) {
	var rows strings.Builder
	text := func(value string) {
		fmt.Fprint(&rows, " ", len(value))
		for i := range len(value) {
			fmt.Fprint(&rows, " ", value[i])
		}
	}
	record := func(named *Named, tag int, args []string, groups []namedStringGroup) {
		t.Helper()
		got := observeNamedString(named)
		if got == "panic" {
			if named != nil && named.obj != nil {
				t.Fatal("unexpected panic from named type with an object")
			}
			fmt.Fprintf(&rows, "-1|%s\n", got)
			return
		}
		obj := named.Obj()
		path := ""
		if pkg := obj.Pkg(); pkg != nil {
			path = pkg.Path()
		}
		count := len(args)
		if tag == 2 {
			count = len(groups)
		}
		fmt.Fprintf(&rows, "%d %d", tag, count)
		text(path)
		text(obj.Name())
		for _, arg := range args {
			text(arg)
		}
		for _, group := range groups {
			fmt.Fprintf(&rows, " %d", len(group.names))
			for _, name := range group.names {
				text(name)
			}
			text(group.bound)
		}
		fmt.Fprintf(&rows, "|%s\n", got)
	}
	record(nil, 0, nil, nil)
	record(new(Named), 0, nil, nil)

	foreign := NewPackage("example.net/foreign", "foreign")
	foreignType := NewNamed(NewTypeName(token.NoPos, foreign, "型", nil), Typ[Int], nil)
	arguments := []struct {
		typ  Type
		text string
	}{
		{Typ[Int], "int"},
		{Typ[String], "string"},
		{Typ[Bool], "bool"},
		{NewPointer(Typ[Int]), "*int"},
		{NewSlice(Typ[Int]), "[]int"},
		{NewArray(Typ[String], 2), "[2]string"},
		{NewMap(Typ[String], Typ[Int]), "map[string]int"},
		{foreignType, "example.net/foreign.型"},
	}
	any := Universe.Lookup("any").Type()
	comparable := Universe.Lookup("comparable").Type()
	for _, fixture := range []struct {
		pkg  *Package
		name string
	}{
		{nil, "Local"},
		{NewPackage("", "library"), "NoPath"},
		{NewPackage("example.org/library", "shortname"), "Exported"},
		{NewPackage("example.org/日本", "jp"), "型"},
		{NewPackage("raw/\xff", "raw"), "Raw\x80"},
		{NewPackage("example.org/path.with.dots", "dots"), ""},
	} {
		newName := func(bounds ...Type) *Named {
			obj := NewTypeName(token.NoPos, fixture.pkg, fixture.name, nil)
			named := NewNamed(obj, NewStruct(nil, nil), nil)
			if len(bounds) != 0 {
				params := make([]*TypeParam, len(bounds))
				for i, bound := range bounds {
					param := NewTypeName(token.NoPos, fixture.pkg, string(rune('T'+i)), nil)
					params[i] = NewTypeParam(param, bound)
				}
				named.SetTypeParams(params)
			}
			return named
		}
		plain, single, pair := newName(), newName(any), newName(any, any)
		record(plain, 0, nil, nil)
		record(single, 2, nil, []namedStringGroup{{[]string{"T"}, "any"}})
		record(pair, 2, nil, []namedStringGroup{{[]string{"T", "U"}, "any"}})
		record(newName(any, comparable), 2, nil, []namedStringGroup{
			{[]string{"T"}, "any"}, {[]string{"U"}, "comparable"},
		})
		record(newName(new(Interface).Complete(), new(Interface).Complete()), 2, nil, []namedStringGroup{
			{[]string{"T"}, "interface{}"}, {[]string{"U"}, "interface{}"},
		})
		context := NewContext()
		instantiate := func(origin *Named, args ...Type) *Named {
			value, err := Instantiate(context, origin, args, true)
			if err != nil {
				t.Fatal(err)
			}
			return value.(*Named)
		}
		for _, a := range arguments {
			record(instantiate(single, a.typ), 1, []string{a.text}, nil)
			for _, b := range arguments {
				record(instantiate(pair, a.typ, b.typ), 1, []string{a.text, b.text}, nil)
			}
		}
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "named.go", `package fixture
type Pair[A,B any] struct{ Head A; Tail B }
var P Pair[int,string]
var Q Pair[string,int]
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{}
	pkg, err := (&Config{}).Check("example.org/fixture", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	record(pkg.Scope().Lookup("P").Type().(*Named), 1, []string{"int", "string"}, nil)
	record(pkg.Scope().Lookup("Q").Type().(*Named), 1, []string{"string", "int"}, nil)

	if err := os.WriteFile(os.Getenv("GOLEAN_NAMED_STRING_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
