package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type leanFieldProfile struct {
	kind, length int
	names        []int
}

func TestGoLeanFilterFieldList(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_FIELD_LIST_ROWS"))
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
	identNames := []string{"hidden", "M", "Ω", "\xff"}
	typeNames := []string{"A", "a", "int"}
	wire := func(values []int) string {
		parts := make([]string, len(values))
		for i, v := range values {
			parts[i] = strconv.Itoa(v)
		}
		return strings.Join(parts, ",")
	}
	run := func(receiver bool, parentMode int, ownerPresent, view, nonnil bool, length int, profiles ...leanFieldProfile) {
		fmt.Fprintf(w, "%d %d %d %d %d %d", bit(receiver), parentMode, bit(ownerPresent), bit(view), bit(nonnil), length)
		var r *reader
		var parent *namedType
		if receiver {
			r = &reader{types: map[string]*namedType{}}
		}
		if parentMode > 0 {
			parent = new(namedType)
			if parentMode == 1 {
				parent.embedded = embeddedSet{}
			}
		}
		var owner *ast.InterfaceType
		if ownerPresent {
			owner = new(ast.InterfaceType)
		}
		var backing []*ast.Field
		if nonnil {
			backing = make([]*ast.Field, len(profiles))
		}
		var fields *ast.FieldList
		if view {
			fields = &ast.FieldList{Opening: 3, Closing: 8, List: backing[:length]}
		}
		type nameView struct {
			original []*ast.Ident
			names    []*ast.Ident
			ids      map[*ast.Ident]int
		}
		names := make([]nameView, len(profiles))
		nested := make(map[int]*ast.StructType)
		identities := map[*ast.Field]int{nil: 0}
		for i, profile := range profiles {
			id := i + 1
			fmt.Fprintf(w, " -9 %d %d", profile.kind, profile.length)
			for _, name := range profile.names {
				fmt.Fprintf(w, " %d", name)
			}
			if profile.kind < 0 {
				continue
			}
			field := new(ast.Field)
			if len(profile.names) > 0 {
				cells := make([]*ast.Ident, len(profile.names))
				ids := map[*ast.Ident]int{nil: 0}
				for j, key := range profile.names {
					if key >= 0 {
						value := ast.NewIdent(identNames[key])
						ids[value] = j + 1
						cells[j] = value
					}
				}
				names[i] = nameView{original: cells, names: slices.Clone(cells), ids: ids}
				field.Names = cells[:profile.length]
			}
			switch profile.kind {
			case 0:
				field.Type = ast.NewIdent("named")
			case 1:
				typ := &ast.StructType{Fields: &ast.FieldList{List: []*ast.Field{
					{Names: []*ast.Ident{ast.NewIdent("hidden")}, Type: ast.NewIdent("int")},
					{Names: []*ast.Ident{ast.NewIdent("Visible")}, Type: ast.NewIdent("int")},
				}}}
				field.Type = typ
				nested[id] = typ
			case 2:
				field.Type = ast.NewIdent("A")
			case 3:
				field.Type = ast.NewIdent("a")
			case 4:
				field.Type = ast.NewIdent("int")
			case 5:
				field.Type = &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("A")}
			case 6:
				field.Type = &ast.SelectorExpr{X: ast.NewIdent("pkg"), Sel: ast.NewIdent("int")}
			case 7:
				field.Type = &ast.BinaryExpr{}
			case 8:
				field.Type = (*ast.Ident)(nil)
			case 9:
				field.Type = (*ast.ParenExpr)(nil)
			case 10:
				field.Type = &ast.StarExpr{X: ast.NewIdent("A")}
			case 11:
				field.Type = &ast.StarExpr{X: ast.NewIdent("int")}
			}
			backing[i] = field
			identities[field] = id
		}
		original := slices.Clone(backing)
		expected := slices.Clone(backing)
		wantLengths := make([]int, len(profiles))
		for i, profile := range profiles {
			wantLengths[i] = profile.length
		}
		wantPanic, wantRemoved := false, false
		var wantRemembered int
		marked := map[string]bool{}
		edges := map[string]bool{}
		var wantFiltered []int
		kept := 0
		if view {
			for i, profile := range profiles[:length] {
				keep := false
				if profile.kind < 0 {
					wantPanic = true
					break
				}
				if profile.length == 0 {
					if profile.kind == 8 || profile.kind == 9 {
						wantPanic = true
						break
					}
					name := ""
					switch profile.kind {
					case 2, 5, 10:
						name = "A"
					case 3:
						name = "a"
					case 4, 6, 11:
						name = "int"
					case 0:
						name = "named"
					}
					if name != "" && profile.kind != 5 && profile.kind != 6 && parentMode != 0 {
						if !receiver {
							wantPanic = true
							break
						}
						marked[name] = true
						if parentMode == 2 {
							wantPanic = true
							break
						}
						edges[name] = profile.kind == 10 || profile.kind == 11
					}
					switch name {
					case "":
						keep = ownerPresent
					case "A":
						keep = true
					case "int":
						if ownerPresent {
							if !receiver {
								wantPanic = true
								break
							}
							wantRemembered++
							keep = true
						}
					}
					if wantPanic {
						break
					}
				} else {
					cursor := 0
					for j, key := range profile.names[:profile.length] {
						if key < 0 {
							wantPanic = true
							break
						}
						if key == 1 || key == 2 {
							names[i].names[cursor] = names[i].original[j]
							cursor++
						}
					}
					if wantPanic {
						break
					}
					wantLengths[i] = cursor
					wantRemoved = wantRemoved || cursor < profile.length
					keep = cursor > 0
				}
				if keep {
					if profile.kind == 9 {
						wantPanic = true
						break
					}
					if profile.kind == 1 {
						wantFiltered = append(wantFiltered, i+1)
					}
					expected[kept] = original[i]
					kept++
				}
			}
			wantRemoved = wantRemoved || kept < length
		}
		var gotRemoved bool
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			gotRemoved = r.filterFieldList(parent, fields, owner)
			return
		}()
		if failed != wantPanic || !failed && gotRemoved != wantRemoved {
			t.Fatalf("panic=%v/%v removed=%v/%v", failed, wantPanic, gotRemoved, wantRemoved)
		}
		if !slices.Equal(backing, expected) {
			t.Fatal("outer backing changed outside expected compaction")
		}
		width := "-"
		if fields != nil {
			wanted := kept
			if failed {
				wanted = length
			}
			if len(fields.List) != wanted || cap(fields.List) != cap(backing) || (fields.List == nil) != (backing == nil) ||
				fields.Opening != 3 || fields.Closing != 8 || cap(backing) > 0 && &fields.List[:cap(backing)][0] != &backing[0] {
				t.Fatal("outer field header or backing differs")
			}
			width = strconv.Itoa(len(fields.List))
		}
		projected := make([]string, 0, length)
		if view {
			for i, field := range original[:length] {
				if field == nil {
					projected = append(projected, "-")
					continue
				}
				v := names[i]
				if len(field.Names) != wantLengths[i] || cap(field.Names) != cap(v.original) || (field.Names == nil) != (v.original == nil) ||
					cap(v.original) > 0 && &field.Names[:cap(field.Names)][0] != &v.original[0] || !slices.Equal(v.names, v.original) {
					t.Fatal("name slice compaction differs")
				}
				tail := "nil"
				if v.original != nil {
					observed := make([]int, len(v.original))
					for j, id := range v.original {
						observed[j] = v.ids[id]
					}
					tail = wire(observed)
				}
				projected = append(projected, fmt.Sprintf("%d,%s", len(field.Names), tail))
			}
		}
		var filtered []int
		for id, typ := range nested {
			if typ.Incomplete {
				if len(typ.Fields.List) != 1 {
					t.Fatal("nested field filtering differs")
				}
				filtered = append(filtered, id)
			}
		}
		slices.Sort(filtered)
		if !slices.Equal(filtered, wantFiltered) {
			t.Fatal("unexpected type filtering calls")
		}
		var markedWire []int
		if r != nil {
			if len(r.types) != len(marked) {
				t.Fatal("type map entry count differs")
			}
			for i, key := range typeNames {
				if t := r.types[key]; t != nil && t.isEmbedded {
					markedWire = append(markedWire, i+1)
				}
				if (r.types[key] != nil) != marked[key] {
					t.Fatal("registered type differs")
				}
			}
			if len(r.fixmap["int"]) != wantRemembered {
				t.Fatal("remembered interface count differs")
			}
			for _, target := range r.fixmap["int"] {
				if target != owner {
					t.Fatal("interface identity differs")
				}
			}
		}
		edgeWire := []string{"-", "-", "-"}
		if parent != nil {
			if len(parent.embedded) != len(edges) {
				t.Fatal("edge count differs")
			}
			for id, pointer := range parent.embedded {
				offset := slices.Index(typeNames, id.name)
				if offset < 0 || r.types[id.name] != id || edges[id.name] != pointer {
					t.Fatal("edge identity differs")
				}
				edgeWire[offset] = strconv.Itoa(bit(pointer))
			}
		}
		status := "ok"
		flag := strconv.Itoa(bit(gotRemoved))
		if failed {
			status = "panic"
			flag = "-"
		}
		backingWire := "nil"
		if view && backing != nil {
			out := make([]int, len(backing))
			for i, field := range backing {
				out[i] = identities[field]
			}
			backingWire = wire(out)
		}
		fmt.Fprintf(w, "~%s:%s:%s:%s:%s:%s:%s:%d:%s\n", status, flag, width, backingWire, strings.Join(projected, "|"), wire(markedWire), strings.Join(edgeWire, ","), wantRemembered, wire(filtered))
	}
	anon := func(kind int) leanFieldProfile { return leanFieldProfile{kind: kind} }
	named := func(kind, length int, names ...int) leanFieldProfile { return leanFieldProfile{kind, length, names} }
	run(false, 0, false, false, false, 0)
	run(false, 0, false, true, true, 0)
	run(true, 1, false, true, true, 4, anon(2), anon(3), anon(4), anon(10))
	run(true, 1, true, true, true, 5, anon(2), anon(4), anon(6), anon(7), anon(11))
	run(false, 0, true, true, true, 2, anon(7), anon(4))
	run(true, 2, true, true, true, 3, anon(5), anon(2), anon(4))
	run(true, 0, false, true, true, 4, named(1, 2, 0, 1, 2), named(0, 1, 0), named(9, 1, 1), named(1, 1, 2))
	run(true, 0, false, true, true, 2, named(0, 3, 0, 1, -1, 2), named(1, 1, 2))
	run(true, 0, true, true, true, 2, named(0, 1, 1), anon(8))
	run(true, 0, true, true, true, 2, anon(1), anon(-1))
	run(true, 0, false, true, true, 2, named(0, 1, 1), anon(2))
	run(false, 1, true, true, true, 1, anon(2))

	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			entries := make([]leanFieldProfile, rng.IntN(10))
			for i := range entries {
				k := rng.IntN(13) - 1
				entries[i] = anon(k)
				if k == 0 || k == 9 || k == 1 && rng.IntN(2) == 0 {
					length := 1 + rng.IntN(4)
					cells := make([]int, length+rng.IntN(3))
					for j := range cells {
						cells[j] = rng.IntN(5) - 1
					}
					entries[i] = named(k, length, cells...)
				}
			}
			run(rng.IntN(4) != 0, rng.IntN(3), rng.IntN(2) == 0, rng.IntN(7) != 0, true,
				rng.IntN(len(entries)+1), entries...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
