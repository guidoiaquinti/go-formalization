package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

type leanCollectType struct {
	index  int
	phases [6]int
	decl   bool
}

func TestGoLeanCollectTypes(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COLLECT_TYPES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	names := []string{"", "_", "T", "U", "β", "\xff"}
	phases := []string{"C", "V", "F", "M", "I", "S"}
	allKeys := slices.Clone(names)
	for _, name := range names {
		for _, phase := range phases {
			allKeys = append(allKeys, name+"."+phase)
		}
	}
	run := func(mode int, codes []int, rows ...*leanCollectType) {
		fmt.Fprintf(w, "%d", mode)
		var pkg *Package
		if mode > 0 {
			pkg = new(Package)
		}
		var old map[string]bool
		want := map[string]bool{}
		if mode == 2 {
			old = map[string]bool{}
			pkg.syms = old
		}
		for i, key := range allKeys {
			code := 0
			if i < len(codes) {
				code = codes[i]
			}
			fmt.Fprintf(w, " %d", code)
			if old != nil && code != 0 {
				old[key] = code == 2
				want[key] = code == 2
			}
		}
		fmt.Fprint(w, " -8")
		var types []*Type
		wantPanic := false
		for _, row := range rows {
			if row == nil {
				fmt.Fprint(w, " -9 -1")
				types = append(types, nil)
				wantPanic = true
				continue
			}
			fmt.Fprintf(w, " -9 %d", row.index)
			for _, phase := range row.phases {
				fmt.Fprintf(w, " %d", phase)
			}
			fmt.Fprintf(w, " %d", bit(row.decl))
			name := names[row.index]
			t := &Type{Name: name}
			aliases := names[(row.index+1)%len(names)]
			key := func(index int) string {
				if row.phases[index] == 3 {
					return aliases
				}
				return name + "." + phases[index]
			}
			if row.phases[0] != 0 {
				t.Consts = []*Value{{Names: []string{key(0)}}}
				if row.phases[0] == 2 {
					t.Consts = append(t.Consts, nil)
				}
			}
			if row.phases[1] != 0 {
				t.Vars = []*Value{{Names: []string{key(1)}}}
				if row.phases[1] == 2 {
					t.Vars = append(t.Vars, nil)
				}
			}
			if row.phases[2] != 0 {
				t.Funcs = []*Func{{Name: key(2)}}
				if row.phases[2] == 2 {
					t.Funcs = append(t.Funcs, nil)
				}
			}
			if row.phases[3] != 0 {
				recv := "*" + name + "[P]"
				t.Methods = []*Func{{Name: "M", Recv: recv}}
				if row.phases[3] == 2 {
					t.Methods = append(t.Methods, nil)
				}
			}
			if row.decl {
				t.Decl = &ast.GenDecl{}
				if row.phases[4] != 0 {
					fields := []*ast.Ident{ast.NewIdent("I")}
					if row.phases[4] == 2 {
						fields = append(fields, nil)
					}
					spec := &ast.TypeSpec{Type: &ast.InterfaceType{Methods: &ast.FieldList{List: []*ast.Field{{Names: fields}}}}}
					t.Decl.Specs = append(t.Decl.Specs, spec)
				}
				if row.phases[5] != 0 {
					fields := []*ast.Ident{ast.NewIdent("S")}
					if row.phases[5] == 2 {
						fields = append(fields, nil)
					}
					spec := &ast.TypeSpec{Type: &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{{Names: fields}}}}}
					t.Decl.Specs = append(t.Decl.Specs, spec)
				}
			}
			types = append(types, t)
			if wantPanic || want[name] {
				continue
			}
			if mode != 2 {
				wantPanic = true
				continue
			}
			want[name] = true
			for i, phase := range row.phases {
				if i == 4 && !row.decl {
					wantPanic = true
					break
				}
				if phase != 0 {
					want[key(i)] = true
				}
				if phase == 2 {
					wantPanic = true
					break
				}
			}
		}
		original := slices.Clone(types)
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			pkg.collectTypes(types)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		if !slices.Equal(types, original) {
			t.Fatal("outer type list changed")
		}
		status := "ok"
		if failed {
			status = "panic"
		}
		if pkg == nil {
			fmt.Fprintf(w, "~%s:nilpkg\n", status)
			return
		}
		if old == nil {
			if pkg.syms != nil {
				t.Fatal("nil map allocated")
			}
			fmt.Fprintf(w, "~%s:nilmap\n", status)
			return
		}
		if len(pkg.syms) != len(want) {
			t.Fatalf("symbol count got %d want %d", len(pkg.syms), len(want))
		}
		for name, expected := range want {
			value, present := pkg.syms[name]
			if !present || value != expected {
				t.Fatalf("symbol %q disagrees", name)
			}
		}
		old["map-identity"] = true
		if !pkg.syms["map-identity"] {
			t.Fatal("original map replaced")
		}
		delete(old, "map-identity")
		fmt.Fprintf(w, "~%s:", status)
		for i, key := range allKeys {
			if i > 0 {
				fmt.Fprint(w, ",")
			}
			value, present := pkg.syms[key]
			code := 0
			if present {
				code = 1
				if value {
					code = 2
				}
			}
			fmt.Fprint(w, code)
		}
		fmt.Fprintln(w)
	}
	all := [6]int{1, 1, 1, 1, 1, 1}
	empty := [6]int{}
	row := func(index int, phases [6]int, decl bool) *leanCollectType {
		return &leanCollectType{index, phases, decl}
	}
	run(0, nil)
	run(1, nil)
	run(0, nil, row(0, all, true))
	run(1, nil, row(0, all, true))
	run(2, nil, nil, row(0, all, true))
	run(2, []int{2}, row(0, all, false), row(1, all, true))
	run(2, []int{1}, row(0, all, true), row(0, all, false))
	run(2, nil, row(0, [6]int{3, 1, 1, 1, 1, 1}, true), row(1, all, false))
	run(2, nil, row(2, empty, false))
	run(2, nil, row(2, [6]int{1, 1, 2, 1, 1, 1}, true))
	run(2, nil, row(2, [6]int{1, 1, 1, 1, 2, 1}, true))
	run(2, nil, row(2, [6]int{1, 1, 1, 1, 1, 2}, true))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			codes := make([]int, len(allKeys))
			for i := range codes {
				if rng.IntN(10) == 0 {
					codes[i] = rng.IntN(3)
				}
			}
			rows := make([]*leanCollectType, rng.IntN(7))
			for i := range rows {
				if rng.IntN(13) == 0 {
					continue
				}
				var phases [6]int
				for j := range phases {
					x := rng.IntN(9)
					if x <= 2 {
						phases[j] = 1
					} else if x == 3 {
						phases[j] = 2
					} else if x == 4 && j < 3 {
						phases[j] = 3
					}
				}
				rows[i] = row(rng.IntN(len(names)), phases, rng.IntN(8) != 0)
			}
			run(rng.IntN(3), codes, rows...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
