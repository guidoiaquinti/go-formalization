package types

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"testing"
)

type setImportsView struct {
	start, stop, limit int
}

type setImportsMetadata struct {
	path, name, version string
	scope               *Scope
	complete, fake, cgo bool
}

func captureSetImportsMetadata(p *Package) setImportsMetadata {
	return setImportsMetadata{p.path, p.name, p.goVersion, p.scope, p.complete, p.fake, p.cgo}
}

func applySetImports(t *testing.T, pkg *Package, view setImportsView, backing []*Package, bias int) string {
	t.Helper()
	var argument []*Package
	if view.start >= 0 {
		argument = backing[view.start:view.stop:view.limit]
	}
	pkg.SetImports(argument)
	got := pkg.imports
	if (got == nil) != (argument == nil) || len(got) != len(argument) || cap(got) != cap(argument) {
		t.Fatalf("view %v: stored slice has nil=%t, len=%d, cap=%d", view, got == nil, len(got), cap(got))
	}
	if got == nil {
		return "nil"
	}
	var row strings.Builder
	fmt.Fprint(&row, cap(got))
	for i, entry := range got {
		if entry != backing[view.start+i] {
			t.Fatalf("view %v: pointer at %d changed", view, i)
		}
		fmt.Fprintf(&row, ",%d", bias+view.start+i)
	}
	if cap(got) > 0 {
		// Prefer a spare-capacity entry where present. This checks that the
		// setter keeps the view itself even when its length is zero.
		index := cap(got) - 1
		returned := got[:cap(got)]
		base := view.start + index
		saved := backing[base]
		returned[index] = nil
		if backing[base] != nil {
			t.Fatalf("view %v: stored write did not reach input storage", view)
		}
		backing[base] = saved
		if returned[index] != saved {
			t.Fatalf("view %v: input write did not reach stored storage", view)
		}
	}
	return row.String()
}

func TestGoLeanPackageSetImports(t *testing.T) {
	views := []setImportsView{{-1, -1, -1}}
	for start := range 5 {
		for stop := start; stop <= 4; stop++ {
			for limit := stop; limit <= 4; limit++ {
				views = append(views, setImportsView{start, stop, limit})
			}
		}
	}
	var first, second [4]*Package
	for i := range first {
		first[i] = NewPackage("example/identical", "p")
		second[i] = NewPackage("example/identical", "p")
	}
	var rows strings.Builder
	for tag := range 2 {
		for _, a := range views {
			for _, b := range views {
				pkg := new(Package)
				if tag == 1 {
					pkg = NewPackage("example/owner", "owner")
					pkg.complete, pkg.fake, pkg.cgo = true, true, true
					pkg.goVersion = "go1.27"
				}
				before := captureSetImportsMetadata(pkg)
				one := applySetImports(t, pkg, a, first[:], 11)
				if got := captureSetImportsMetadata(pkg); got != before {
					t.Fatalf("first setter changed metadata from %+v to %+v", before, got)
				}
				two := applySetImports(t, pkg, b, second[:], 21)
				if got := captureSetImportsMetadata(pkg); got != before {
					t.Fatalf("second setter changed metadata from %+v to %+v", before, got)
				}
				fmt.Fprintf(&rows, "%d %d %d %d %d %d %d|%d:%s;%d:%s\n",
					tag, a.start, a.stop, a.limit, b.start, b.stop, b.limit, tag, one, tag, two)
			}
		}
	}
	func() {
		defer func() {
			if _, ok := recover().(runtime.Error); !ok {
				t.Fatal("typed nil package did not panic with runtime.Error")
			}
			fmt.Fprintln(&rows, "-2|panic")
		}()
		(*Package)(nil).SetImports(first[:])
	}()
	if err := os.WriteFile(os.Getenv("GOLEAN_TYPES_PACKAGE_SET_IMPORTS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
