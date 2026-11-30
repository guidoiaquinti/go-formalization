package types

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPackageFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_PACKAGE_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 2677
	if override := os.Getenv("GOLEAN_PACKAGE_FORMAT_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(f)
	edges := [][2]int{{0, 1}, {0, 4}, {0, 3}, {1, 3}, {1, 2}, {3, 2}, {2, 0}}
	for row := 0; ; row++ {
		var c struct {
			Op, Mask, Query, Mode int
			Want                  string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row == count {
				t.Logf("%d pinned package format rows", row)
				return
			}
			t.Fatalf("row %d: %v", row, err)
		}
		pkgs := []*Package{NewPackage("demo/root", "root"), NewPackage("lib/one", "dup"), NewPackage("lib/two", "dup"),
			NewPackage("lib/solo", "solo"), NewPackage("lib/one", "dup"), {}, nil}
		for i, edge := range edges {
			if c.Mask&(1<<i) != 0 {
				from, to := pkgs[edge[0]], pkgs[edge[1]]
				from.imports = append(from.imports, to)
			}
		}
		reachable := func(roots ...int) [5]bool {
			var seen [5]bool
			for _, root := range roots {
				seen[root] = true
			}
			for range len(seen) {
				for i, edge := range edges {
					if seen[edge[0]] && c.Mask&(1<<i) != 0 {
						seen[edge[1]] = true
					}
				}
			}
			return seen
		}
		renderExpected := func(seen [5]bool) string {
			var ids, paths []string
			for id, yes := range seen {
				if yes {
					p := pkgs[id]
					ids = append(ids, strconv.Itoa(id))
					s := p.name + "=" + p.path
					if !slices.Contains(paths, s) {
						paths = append(paths, s)
					}
				}
			}
			slices.Sort(paths)
			return strings.Join(ids, ",") + ":" + strings.Join(paths, ",")
		}
		renderNative := func(check *Checker) string {
			if check.seenPkgMap == nil && check.pkgPathMap == nil {
				return "-"
			}
			var seen, paths []string
			for i, p := range pkgs[:5] {
				if check.seenPkgMap[p] {
					seen = append(seen, strconv.Itoa(i))
				}
			}
			if len(seen) != len(check.seenPkgMap) || check.seenPkgMap == nil || check.pkgPathMap == nil {
				t.Fatal("unexpected cached package identity or partial cache")
			}
			for name, list := range check.pkgPathMap {
				for path, yes := range list {
					if !yes {
						t.Fatal("false path membership")
					}
					paths = append(paths, name+"="+path)
				}
			}
			slices.Sort(paths)
			return strings.Join(seen, ",") + ":" + strings.Join(paths, ",")
		}
		check := &Checker{pkg: pkgs[0]}
		initMaps := func() {
			check.seenPkgMap = make(map[*Package]bool)
			check.pkgPathMap = make(map[string]map[string]bool)
		}
		qualifier := func(index int) string {
			if index == 0 {
				return ""
			}
			reached := reachable(0)
			query := pkgs[index]
			paths := map[string]bool{}
			for id, yes := range reached {
				if yes && pkgs[id].name == query.name {
					paths[pkgs[id].path] = true
				}
			}
			if len(paths) > 1 {
				return "\"" + query.path + "\""
			}
			return query.name
		}
		var got, want string
		switch c.Op {
		case 0:
			initMaps()
			roots := []int{c.Query}
			if c.Mode != 0 {
				check.markImports(pkgs[4])
				roots = append(roots, 4)
			}
			check.markImports(pkgs[c.Query])
			got, want = renderNative(check), renderExpected(reachable(roots...))
			pkgs[c.Query].imports = append(pkgs[c.Query].imports, NewPackage("new/import", "new"))
			check.markImports(pkgs[c.Query])
			if renderNative(check) != got {
				t.Fatal("markImports revisited an identity already in its cache")
			}
		case 1:
			if c.Mode != 0 {
				initMaps()
				check.markImports(pkgs[0])
			}
			got = check.qualifier(pkgs[c.Query]) + "|" + renderNative(check)
			cache := "-"
			if c.Mode != 0 || c.Query != 0 {
				cache = renderExpected(reachable(0))
			}
			want = qualifier(c.Query) + "|" + cache
			if cache != "-" {
				old := qualifier(1)
				pkgs[0].imports = append(pkgs[0].imports, NewPackage("new/import", "dup"))
				if check.qualifier(pkgs[1]) != old || renderNative(check) != cache {
					t.Fatal("qualifier refreshed an already initialized import cache")
				}
			}
		case 2:
			p := pkgs[c.Query]
			var qf Qualifier
			calls := 0
			if c.Mode != 0 {
				qf = func(value *Package) string {
					if value != p {
						t.Fatal("qualifier saw wrong package")
					}
					calls++
					if c.Mode == 1 {
						return "custom"
					}
					return ""
				}
			}
			result := packagePrefix(p, qf)
			got = fmt.Sprintf("%s|%d", result, calls)
			want = "|0"
			if p != nil {
				switch c.Mode {
				case 0:
					if p.path != "" {
						want = p.path + ".|0"
					}
				case 1:
					want = "custom.|1"
				case 2:
					want = "|1"
				}
			}
		case 3:
			if c.Mode == 0 {
				check = nil
			}
			iface := NewInterfaceType(nil, nil)
			local := NewNamed(NewTypeName(1, pkgs[0], "N", nil), iface, nil)
			foreign := NewNamed(NewTypeName(1, pkgs[1], "N", nil), iface, nil)
			parameter := NewTypeParam(NewTypeName(1, nil, "T", nil), iface)
			alias := NewAlias(NewTypeName(1, nil, "A", nil), parameter)
			ptrNamed := NewNamed(NewTypeName(1, pkgs[1], "P", nil), NewPointer(iface), nil)
			types := []Type{NewPointer(local), NewPointer(foreign), NewPointer(parameter), NewPointer(alias),
				Typ[Int], (*Pointer)(nil), NewPointer(nil), ptrNamed}
			got = func() (text string) {
				defer func() {
					if recover() != nil {
						text = "panic"
					}
				}()
				return check.interfacePtrError(types[c.Query])
			}()
			paths := [2]string{"demo/root.", "lib/one."}
			if check != nil {
				paths[0] = ""
				paths[1] = qualifier(1) + "."
			}
			stems := []string{"*" + paths[0] + "N", "*" + paths[1] + "N", "*T", "*A", "", "", "", paths[1] + "P"}
			switch c.Query {
			case 0, 1, 7:
				want = "type " + stems[c.Query] + " is pointer to interface, not interface"
			case 2, 3:
				want = "type " + stems[c.Query] + " is pointer to type parameter, not type parameter"
			default:
				want = "panic"
			}
		}
		if got != want || c.Want != want {
			t.Fatalf("row %d %+v: Go %q, Lean %q, want %q", row, c, got, c.Want, want)
		}
	}
}
