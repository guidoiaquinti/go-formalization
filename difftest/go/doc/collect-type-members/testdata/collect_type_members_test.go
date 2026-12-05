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

type leanMemberSpec struct {
	kind   int
	fields [][]int
}

func TestGoLeanCollectTypeMembers(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COLLECT_TYPE_MEMBERS_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	field := func(text string) {
		fmt.Fprintf(w, " %d", len(text))
		for i := range len(text) {
			fmt.Fprintf(w, " %d", text[i])
		}
	}
	members := []string{"", "_", "Field", "Run", "β", "\xff\x00"}
	run := func(mode, decl, initial int, name string, specs ...leanMemberSpec) {
		keys := slices.Clone(members)
		for _, member := range members {
			joined := name + "." + member
			if !slices.Contains(keys, joined) {
				keys = append(keys, joined)
			}
		}
		fmt.Fprintf(w, "%d %d %d %d", mode, decl, len(keys), len(specs))
		field(name)
		for i, key := range keys {
			fmt.Fprintf(w, " %d", (initial+i)%3)
			field(key)
		}
		var typ *Type
		if decl > 0 {
			typ = &Type{Name: name}
		}
		if decl == 2 {
			typ.Decl = new(ast.GenDecl)
		}
		for _, entry := range specs {
			fmt.Fprintf(w, " %d", entry.kind)
			var s ast.Spec
			switch entry.kind {
			case 0:
				s = &ast.ValueSpec{}
			case 1:
				s = (*ast.TypeSpec)(nil)
			case 2:
				s = &ast.TypeSpec{Type: ast.NewIdent("Other")}
			case 3:
				s = &ast.TypeSpec{Type: (*ast.StructType)(nil)}
			case 4:
				s = &ast.TypeSpec{Type: (*ast.InterfaceType)(nil)}
			case 5:
				s = &ast.TypeSpec{Type: &ast.StructType{}}
			case 6:
				s = &ast.TypeSpec{Type: &ast.InterfaceType{}}
			default:
				fmt.Fprintf(w, " %d", len(entry.fields))
				fields := &ast.FieldList{}
				for _, names := range entry.fields {
					if names == nil {
						fmt.Fprint(w, " -1")
						fields.List = append(fields.List, nil)
						continue
					}
					fmt.Fprintf(w, " %d", len(names))
					one := &ast.Field{Type: ast.NewIdent("ignored")}
					for _, id := range names {
						fmt.Fprintf(w, " %d", id)
						if id < 0 {
							one.Names = append(one.Names, nil)
						} else {
							one.Names = append(one.Names, ast.NewIdent(members[id]))
						}
					}
					fields.List = append(fields.List, one)
				}
				if entry.kind == 7 {
					s = &ast.TypeSpec{Type: &ast.StructType{Fields: fields}}
				} else {
					s = &ast.TypeSpec{Type: &ast.InterfaceType{Methods: fields}}
				}
			}
			if decl == 2 {
				typ.Decl.Specs = append(typ.Decl.Specs, s)
			}
		}
		observe := func(wantStruct bool) {
			var p *Package
			var original map[string]bool
			want := map[string]bool{}
			if mode > 0 {
				p = new(Package)
			}
			if mode == 2 {
				original = map[string]bool{}
				p.syms = original
				for i, key := range keys {
					code := (initial + i) % 3
					if code != 0 {
						original[key] = code == 2
						want[key] = code == 2
					}
				}
			}
			wantPanic := decl != 2
			if !wantPanic {
				for _, entry := range specs {
					if entry.kind == 1 || entry.kind == 3 || entry.kind == 4 {
						wantPanic = true
						break
					}
					if entry.kind == 7 && wantStruct || entry.kind == 8 && !wantStruct {
						for _, names := range entry.fields {
							if names == nil {
								wantPanic = true
								break
							}
							for _, id := range names {
								if id < 0 || mode != 2 {
									wantPanic = true
									break
								}
								want[name+"."+members[id]] = true
							}
							if wantPanic {
								break
							}
						}
					}
					if wantPanic {
						break
					}
				}
			}
			failed := func() (failed bool) {
				defer func() { failed = recover() != nil }()
				if wantStruct {
					p.collectStructFields(typ)
				} else {
					p.collectInterfaceMethods(typ)
				}
				return
			}()
			if failed != wantPanic {
				t.Fatalf("struct=%v panic=%v want %v", wantStruct, failed, wantPanic)
			}
			status := "ok"
			if failed {
				status = "panic"
			}
			if p == nil {
				fmt.Fprintf(w, "%s:nilpkg", status)
				return
			}
			if original == nil {
				if p.syms != nil {
					t.Fatal("nil map allocated")
				}
				fmt.Fprintf(w, "%s:nilmap", status)
				return
			}
			if len(p.syms) != len(want) {
				t.Fatalf("symbol count got %d want %d", len(p.syms), len(want))
			}
			for name, expected := range want {
				value, present := p.syms[name]
				if !present || value != expected {
					t.Fatalf("symbol %q disagrees", name)
				}
			}
			probe := "map-identity"
			for slices.Contains(keys, probe) {
				probe += "!"
			}
			original[probe] = true
			if !p.syms[probe] {
				t.Fatal("original map replaced")
			}
			delete(original, probe)
			fmt.Fprintf(w, "%s:", status)
			for i, key := range keys {
				if i > 0 {
					fmt.Fprint(w, ",")
				}
				value, present := p.syms[key]
				code := 0
				if present {
					code = 1
					if value {
						code = 2
					}
				}
				fmt.Fprint(w, code)
			}
		}
		fmt.Fprint(w, "~")
		observe(false)
		fmt.Fprint(w, "|")
		observe(true)
		fmt.Fprintln(w)
	}
	only := func(kind int, fields ...[]int) leanMemberSpec { return leanMemberSpec{kind, fields} }
	run(0, 0, 0, "T")
	run(1, 1, 1, "T")
	run(0, 2, 2, "", only(0), only(5), only(6), only(8, []int{}))
	run(1, 2, 0, "T", only(7, []int{2}), only(8, []int{3}))
	run(2, 2, 1, "T", only(7, []int{2, 0, 1}), only(8, []int{3, 4}))
	run(2, 2, 2, "", only(8, []int{}, []int{0, 3, -1, 5}), only(7, []int{2}))
	run(2, 2, 0, "\xff", only(7, []int{5}, nil, []int{3}), only(8, []int{2}))
	run(2, 2, 1, "T", only(8, []int{3}), only(7, []int{2}), only(3), only(7, []int{5}))
	run(2, 2, 2, "T", only(4), only(8, []int{3}))
	run(2, 2, 0, "T", only(1), only(2))
	run(2, 2, 1, "β", only(7, []int{2, 2}), only(7, []int{2}), only(8, []int{3, 3}))
	run(2, 2, 2, "_", only(7), only(8), only(2), only(0))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			name := make([]byte, rng.IntN(10))
			for j := range name {
				name[j] = byte(rng.Uint32())
			}
			specs := make([]leanMemberSpec, rng.IntN(7))
			for i := range specs {
				entry := &specs[i]
				if rng.IntN(4) == 0 {
					entry.kind = rng.IntN(7)
				} else {
					entry.kind = 7 + rng.IntN(2)
				}
				if entry.kind >= 7 {
					entry.fields = make([][]int, rng.IntN(5))
					for j := range entry.fields {
						if rng.IntN(9) == 0 {
							continue
						}
						entry.fields[j] = make([]int, rng.IntN(5))
						for k := range entry.fields[j] {
							entry.fields[j][k] = rng.IntN(len(members)+1) - 1
						}
					}
				}
			}
			decl := 2
			if rng.IntN(9) == 0 {
				decl = rng.IntN(2)
			}
			run(rng.IntN(3), decl, rng.IntN(3), string(name), specs...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
