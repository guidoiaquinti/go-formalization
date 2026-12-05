package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type filterTypeSample struct {
	decl   int      // negative for a nil declaration
	groups [4][]int // nil group is a nil slice; negative entries are nil pointers
}

func observeFilterTypes(view []*Type, filter Filter) (result []*Type, panicked bool) {
	defer func() { panicked = recover() != nil }()
	return filterTypes(view, filter), false
}

func typeFilterGroupWire[T comparable](live, backing []T, ids map[T]int) string {
	if live == nil {
		return "0:nil"
	}
	parts := make([]string, len(backing))
	for i, entry := range backing {
		parts[i] = strconv.Itoa(ids[entry])
	}
	return strconv.Itoa(len(live)) + ":" + strings.Join(parts, ",")
}

func TestGoLeanFilterTypes(t *testing.T) {
	file, err := os.Create(os.Getenv("GOLEAN_DOC_FILTER_TYPES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(file)
	decl := func(b int) *ast.GenDecl {
		if b < 0 {
			return nil
		}
		return &ast.GenDecl{Specs: []ast.Spec{&ast.ValueSpec{Names: []*ast.Ident{{Name: string([]byte{byte(b)})}}}}}
	}
	encode := func(b int) int {
		if b < 0 {
			return -1
		}
		return 3*b + b%3
	}
	emit := func(input []*filterTypeSample, length int, callback bool) {
		t.Helper()
		var types []*Type
		if input != nil {
			types = make([]*Type, len(input))
		}
		var row strings.Builder
		kind, callbackFlag := 0, 0
		if input != nil {
			kind = 1
		}
		if callback {
			callbackFlag = 1
		}
		fmt.Fprintf(&row, "%d %d %d", kind, length, callbackFlag)
		typeIds := map[*Type]int{}
		valueIds := map[*Value]int{}
		funcIds := map[*Func]int{}
		for i, cell := range input {
			row.WriteString(" -5")
			if cell == nil {
				row.WriteString(" -1")
				continue
			}
			target := &Type{Decl: decl(cell.decl)}
			types[i], typeIds[target] = target, i+1
			fmt.Fprintf(&row, " %d", encode(cell.decl))
			for j, members := range cell.groups {
				row.WriteString(" -4")
				if members == nil {
					row.WriteString(" -2")
					continue
				}
				if j < 2 {
					group := make([]*Value, len(members))
					for k, b := range members {
						fmt.Fprintf(&row, " %d", encode(b))
						if b >= 0 {
							group[k] = &Value{Decl: decl(b)}
							valueIds[group[k]] = k + 1
						}
					}
					if j == 0 {
						target.Consts = group
					} else {
						target.Vars = group
					}
				} else {
					group := make([]*Func, len(members))
					for k, b := range members {
						fmt.Fprintf(&row, " %d", encode(b))
						if b >= 0 {
							group[k] = &Func{Name: string([]byte{byte(b)})}
							funcIds[group[k]] = k + 1
						}
					}
					if j == 2 {
						target.Funcs = group
					} else {
						target.Methods = group
					}
				}
			}
		}

		original := append([]*Type(nil), types...)
		var c, v [][]*Value
		var f, m [][]*Func
		for _, cell := range original[:length] {
			if cell == nil {
				c, v, f, m = append(c, nil), append(v, nil), append(f, nil), append(m, nil)
			} else {
				c, v, f, m = append(c, cell.Consts), append(v, cell.Vars), append(f, cell.Funcs), append(m, cell.Methods)
			}
		}
		var calls []string
		var filter Filter
		if callback {
			filter = func(name string) bool {
				calls = append(calls, strconv.Itoa(int(name[0])))
				switch name[0] % 3 {
				case 1:
					return true
				case 2:
					panic("filterTypes callback")
				}
				return false
			}
		}
		result, panicked := observeFilterTypes(types[:length], filter)
		returnLen := "panic"
		if !panicked {
			returnLen = strconv.Itoa(len(result))
			if cap(result) != cap(types) || (result == nil) != (types == nil) ||
				(cap(result) > 0 && &result[:cap(result)][0] != &types[0]) {
				t.Fatalf("wrong outer view: %s", row.String())
			}
		}
		backing := "nil"
		if types != nil {
			ids := make([]string, len(types))
			for i, td := range types {
				ids[i] = strconv.Itoa(typeIds[td])
			}
			backing = strings.Join(ids, ",")
		}
		updated := make([]string, length)
		for i, td := range original[:length] {
			updated[i] = "nil"
			if td == nil {
				continue
			}
			if cap(td.Consts) != cap(c[i]) || cap(td.Vars) != cap(v[i]) ||
				cap(td.Funcs) != cap(f[i]) || cap(td.Methods) != cap(m[i]) {
				t.Fatal("filterTypes changed nested slice capacity")
			}
			updated[i] = strings.Join([]string{
				typeFilterGroupWire(td.Consts, c[i], valueIds),
				typeFilterGroupWire(td.Vars, v[i], valueIds),
				typeFilterGroupWire(td.Funcs, f[i], funcIds),
				typeFilterGroupWire(td.Methods, m[i], funcIds),
			}, ";")
		}
		fmt.Fprintf(out, "%s~%s:%s@%s@%s\n", row.String(), returnLen, backing,
			strings.Join(updated, "|"), strings.Join(calls, ","))
	}
	empty := &filterTypeSample{decl: 0}
	retained := &filterTypeSample{decl: 1, groups: [4][]int{{2}, {-1}, nil, {255}}}
	emit(nil, 0, false)
	emit([]*filterTypeSample{}, 0, true)
	emit([]*filterTypeSample{nil}, 0, false)
	emit([]*filterTypeSample{nil, retained}, 2, true)
	emit([]*filterTypeSample{empty, retained}, 2, true)
	emit([]*filterTypeSample{retained, {decl: -1}}, 2, true)
	emit([]*filterTypeSample{{decl: 0, groups: [4][]int{{0, 1}, {0, 1, 2}, {255}, {1}}}}, 1, true)
	emit([]*filterTypeSample{{decl: 0, groups: [4][]int{{}, nil, {0, 1}, {0, 1, -1}}}}, 1, true)
	emit([]*filterTypeSample{{decl: 0, groups: [4][]int{{0, 1}, {1}, {-1}, {2}}}}, 1, true)
	emit([]*filterTypeSample{retained}, 1, false)
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17_000 {
			cells := make([]*filterTypeSample, rng.IntN(6))
			for i := range cells {
				if rng.IntN(12) == 0 {
					continue
				}
				cell := &filterTypeSample{decl: rng.IntN(257) - 1}
				for j := range cell.groups {
					if rng.IntN(4) == 0 {
						continue
					}
					group := make([]int, rng.IntN(4))
					for k := range group {
						group[k] = rng.IntN(257) - 1
						if rng.IntN(16) == 0 {
							group[k] = -1
						}
					}
					cell.groups[j] = group
				}
				cells[i] = cell
			}
			emit(cells, rng.IntN(len(cells)+1), rng.IntN(9) != 0)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}
