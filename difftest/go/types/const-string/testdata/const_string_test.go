package types

import (
	"bufio"
	"fmt"
	"go/constant"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestGoLeanTypesConstString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONST_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	typePkg := NewPackage("probe/type-scope", "typeScope")
	named := NewNamed(NewTypeName(1, typePkg, "Number", nil), Typ[Int], nil)
	alias := NewAlias(NewTypeName(2, typePkg, "AliasNumber", nil), named)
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
	write := func(c *Const, name, path, typeText string, hasPackage, hasType bool, occupant int, want string) {
		t.Helper()
		var got string
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = c.String()
		}()
		if c == nil {
			if _, ok := raised.(runtime.Error); !ok {
				t.Fatalf("nil receiver: expected RuntimeError, got %T %v", raised, raised)
			}
			fmt.Fprintln(rows, "-1|panic")
			return
		}
		if raised != nil || got != want {
			t.Fatalf("constant %q path %q: got %q with panic %v, want %q", name, path, got, raised, want)
		}
		fmt.Fprintf(rows, "1 %d", occupant)
		writeText(name, true)
		writeText(path, hasPackage)
		writeText(typeText, hasType)
		fmt.Fprintf(rows, "|%s\n", got)
	}
	for _, p := range []struct {
		hasPackage bool
		path       string
	}{{false, ""}, {true, ""}, {true, "probe/const-scope"}, {true, "probe/café"}} {
		for _, name := range []string{"Value", "inside", "名前"} {
			for _, w := range []struct {
				typ  Type
				text string
			}{
				{nil, ""}, {Typ[Int], "int"}, {Typ[UntypedInt], "untyped int"}, {Typ[UntypedBool], "untyped bool"},
				{named, "probe/type-scope.Number"}, {alias, "probe/type-scope.AliasNumber"},
			} {
				for valueVariant := range 2 {
					val := constant.MakeInt64(int64(valueVariant + 1))
					if w.typ == Typ[UntypedBool] {
						val = constant.MakeBool(valueVariant == 0)
					}
					modes := 1
					if p.hasPackage {
						modes = 3
					}
					for mode := range modes {
						var pkg *Package
						if p.hasPackage {
							pkg = NewPackage(p.path, "constScope")
						}
						obj := NewConst(3, pkg, name, w.typ, val)
						occupant := -1
						qualified := name
						switch mode {
						case 1:
							if previous := pkg.Scope().Insert(obj); previous != nil {
								t.Fatal("unexpected package entry")
							}
							occupant = 1
							if p.path != "" {
								qualified = p.path + "." + name
							}
						case 2:
							sameName := NewConst(3, pkg, name, w.typ, val)
							if previous := pkg.Scope().Insert(sameName); previous != nil {
								t.Fatal("unexpected package entry")
							}
							occupant = 2
						}
						want := "const " + qualified
						if w.typ != nil {
							want += " " + w.text
						}
						write(obj, name, p.path, w.text, p.hasPackage, w.typ != nil, occupant, want)
					}
				}
			}
		}
	}
	for _, w := range []struct{ name, typ string }{{"true", "untyped bool"}, {"false", "untyped bool"}, {"iota", "untyped int"}} {
		obj := Universe.Lookup(w.name).(*Const)
		write(obj, w.name, "", w.typ, false, true, -1, strings.Join([]string{"const", w.name, w.typ}, " "))
	}
	write(nil, "", "", "", false, false, -1, "")
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
