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

func TestGoLeanInstanceString(t *testing.T) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "instances.go", `package fixture
type Pair[A, B any] struct{ Head A; Tail B }
type List[T any] []T
func Choose[A, B any](a A, b B) B { return b }
func Identity[T any](v T) T { return v }
var P Pair[string, int]
var V = Choose(1,"a")
var F = Identity[bool]
`, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &Info{Instances: make(map[*ast.Ident]Instance)}
	pkg, err := (&Config{}).Check("example.org/fixture", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}

	var rows strings.Builder
	record := func(inst Instance, args []string, kind int, typ string) {
		t.Helper()
		count := len(args)
		if inst.TypeArgs == nil {
			count = -1
		} else if inst.TypeArgs.Len() != len(args) {
			t.Fatal("type argument fixture length mismatch")
		}
		fmt.Fprintf(&rows, "%d %d", count, kind)
		for _, field := range append(append([]string(nil), args...), typ) {
			runes := []rune(field)
			fmt.Fprintf(&rows, " %d", len(runes))
			for _, r := range runes {
				fmt.Fprintf(&rows, " %d", r)
			}
		}
		got := inst.String()
		fields := make([]string, len(got))
		for i := range len(got) {
			fields[i] = strconv.Itoa(int(got[i]))
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(fields, ","))
	}
	cases := map[string]struct {
		args []string
		typ  string
	}{
		"Pair":     {[]string{"string", "int"}, "example.org/fixture.Pair[string, int]"},
		"Choose":   {[]string{"int", "string"}, "func(a int, b string) string"},
		"Identity": {[]string{"bool"}, "func(v bool) bool"},
	}
	instances := make(map[string]Instance)
	for ident, inst := range info.Instances {
		instances[ident.Name] = inst
	}
	for _, name := range []string{"Pair", "Choose", "Identity"} {
		inst, ok := instances[name]
		if !ok {
			t.Fatalf("compiler did not record %s", name)
		}
		c := cases[name]
		record(inst, c.args, 2, c.typ)
	}

	foreign := NewPackage("example.net/foreign", "foreign")
	named := NewNamed(NewTypeName(token.NoPos, foreign, "型", nil), Typ[Int], nil)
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
		{NewStruct(nil, nil), "struct{}"},
		{NewChan(SendRecv, Typ[Bool]), "chan bool"},
		{named, "example.net/foreign.型"},
	}
	context := NewContext()
	instantiate := func(name string, args ...Type) Type {
		t.Helper()
		typ, err := Instantiate(context, pkg.Scope().Lookup(name).Type(), args, true)
		if err != nil {
			t.Fatal(err)
		}
		return typ
	}
	for _, a := range arguments {
		one := instantiate("List", a.typ).(*Named)
		record(Instance{TypeArgs: one.TypeArgs(), Type: one}, []string{a.text}, 2,
			"example.org/fixture.List["+a.text+"]")
		for _, b := range arguments {
			pair := instantiate("Pair", a.typ, b.typ).(*Named)
			text := []string{a.text, b.text}
			record(Instance{TypeArgs: pair.TypeArgs(), Type: pair}, text, 2,
				"example.org/fixture.Pair["+a.text+", "+b.text+"]")
			fun := instantiate("Choose", a.typ, b.typ)
			record(Instance{TypeArgs: &TypeList{types: []Type{a.typ, b.typ}}, Type: fun}, text, 2,
				"func(a "+a.text+", b "+b.text+") "+b.text)
		}
	}

	var typedNil *Basic
	record(Instance{}, nil, 0, "")
	record(Instance{Type: typedNil}, nil, 1, "")
	record(Instance{Type: Typ[Int]}, nil, 2, "int")
	record(Instance{TypeArgs: &TypeList{}}, nil, 0, "")
	record(Instance{TypeArgs: &TypeList{}, Type: typedNil}, nil, 1, "")
	record(Instance{TypeArgs: &TypeList{types: []Type{nil}}, Type: Typ[Int]}, []string{"<nil>"}, 2, "int")

	if err := os.WriteFile(os.Getenv("GOLEAN_INSTANCE_STRING_OUTPUT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
