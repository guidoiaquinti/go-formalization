package types

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanTypesLabelString(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_LABEL_STRING"))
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
	for _, p := range []struct {
		hasPackage bool
		path       string
	}{{false, ""}, {true, ""}, {true, "probe/label-scope"}, {true, "probe/café"}} {
		for _, name := range []string{"Jump", "retry", "hidden", "名前", "Ωmega"} {
			for _, w := range []struct {
				typ  Type
				text string
			}{{nil, ""}, {Typ[Invalid], "invalid type"}, {Typ[Int], "int"}} {
				modes := 1
				if p.hasPackage {
					modes = 4
				}
				for mode := range modes {
					var pkg *Package
					if p.hasPackage {
						pkg = NewPackage(p.path, "labelScope")
					}
					obj := NewLabel(1, pkg, name)
					obj.typ = w.typ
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
						pkg.Scope().Insert(NewLabel(1, pkg, name))
						occupant = 2
					case 3:
						// In an ordinary function a label occupies a local scope.
						NewScope(pkg.Scope(), 1, 2, "local").Insert(obj)
					}
					got := obj.String()
					if want := "label " + qualified; got != want {
						t.Fatalf("label %q path %q mode %d stored type %q: got %q, want %q", name, p.path, mode, w.text, got, want)
					}
					fmt.Fprintf(rows, "1 %d", occupant)
					writeText(name, true)
					writeText(p.path, p.hasPackage)
					writeText(w.text, w.typ != nil)
					fmt.Fprintf(rows, "|%s\n", got)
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
				t.Fatalf("nil label panicked %T %v", p, p)
			}
			t.Fatal("nil label returned normally")
		}()
		_ = (*Label)(nil).String()
	}()
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
