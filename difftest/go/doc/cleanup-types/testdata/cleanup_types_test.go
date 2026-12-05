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

type cleanupTypeInput struct {
	id, declared, embedded, factories, methods int
}

var cleanupTypeNames = [...]string{"", "int", "error", "hidden", "Visible", "Ω", "other"}
var cleanupFunctionNames = [...]string{"A", "B", "C"}

func cleanupMembers(mask, id, offset int, tags map[*Func]int) methodSet {
	members := make(methodSet)
	for key, name := range cleanupFunctionNames {
		if mask&(1<<key) == 0 {
			continue
		}
		if key == 2 {
			members[name] = nil
		} else {
			member := &Func{Name: name}
			tags[member] = id*10 + offset + key
			members[name] = member
		}
	}
	return members
}

func TestGoLeanCleanupTypes(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_CLEANUP_TYPES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	out := bufio.NewWriter(f)
	emit := func(all, dot, initial int, entries []cleanupTypeInput) {
		r := reader{types: make(map[string]*namedType), hasDotImp: dot == 1}
		if all == 1 {
			r.mode = AllDecls
		}
		funcTags := map[*Func]int{nil: 0}
		r.funcs = cleanupMembers(initial, 0, 3, funcTags)
		values := []*Value{{}, {}}
		valueTags := make(map[*Value]int)
		for i, v := range values {
			valueTags[v] = i + 1
		}
		r.values = slices.Clone(values)
		types := make(map[int]*namedType)
		byID := make(map[int]cleanupTypeInput)
		keep := make(map[int]bool)
		promoted := make(map[int]bool)
		for _, x := range entries {
			entry := &namedType{
				name: cleanupTypeNames[x.id], isEmbedded: x.embedded == 1,
				funcs:   cleanupMembers(x.factories, x.id, 3, funcTags),
				methods: cleanupMembers(x.methods, x.id, 6, funcTags),
				values:  []*Value{{}, {}},
			}
			if x.declared == 1 {
				entry.decl = &ast.GenDecl{}
			}
			for i, v := range entry.values {
				valueTags[v] = 10*x.id + i + 1
			}
			r.types[entry.name] = entry
			types[x.id], byID[x.id] = entry, x
			visible := all == 1 || x.id == 4 || x.id == 5
			keep[x.id] = visible && x.declared == 1
			promoted[x.id] = x.declared == 0 && (x.id <= 2 || visible && (x.embedded == 1 || dot == 1))
		}
		r.cleanupTypes()
		// Native map iteration is unspecified. The appended value pairs
		// witness the order of every type that can affect package state.
		// Check the complete set of such types before using that order.
		if len(r.values) < 2 || !slices.Equal(r.values[:2], values) || (len(r.values)-2)%2 != 0 {
			t.Fatalf("invalid value prefix or appended pairs: %+v", entries)
		}
		remaining := make(map[int]bool)
		for id, rescue := range promoted {
			if rescue {
				remaining[id] = true
			}
		}
		order := make([]int, 0, len(entries))
		for pair := 2; pair < len(r.values); pair += 2 {
			id := valueTags[r.values[pair]] / 10
			if !remaining[id] || r.values[pair] != types[id].values[0] || r.values[pair+1] != types[id].values[1] {
				t.Fatalf("unexpected promoted value pair for type %d: %+v", id, entries)
			}
			order = append(order, id)
			delete(remaining, id)
		}
		if len(remaining) != 0 {
			t.Fatalf("missing promoted values for %v", remaining)
		}
		for _, x := range entries {
			if !promoted[x.id] {
				order = append(order, x.id)
			}
		}

		wantFuncs := make(map[string]int)
		for key, name := range cleanupFunctionNames {
			if initial&(1<<key) != 0 {
				wantFuncs[name] = []int{3, 4, 0}[key]
			}
			for _, id := range order {
				x := byID[id]
				if !promoted[id] {
					continue
				}
				offset := 0
				_, found := wantFuncs[name]
				if x.factories&(1<<key) != 0 {
					offset = 3
				} else if !found && id > 2 && x.methods&(1<<key) != 0 {
					offset = 6
				}
				if offset != 0 {
					tag := id*10 + offset + key
					if key == 2 {
						tag = 0
					}
					wantFuncs[name] = tag
				}
			}
		}
		if len(r.funcs) != len(wantFuncs) {
			t.Fatalf("function count %d, want %d", len(r.funcs), len(wantFuncs))
		}
		funcs := make([]string, len(cleanupFunctionNames))
		for key, name := range cleanupFunctionNames {
			member, present := r.funcs[name]
			want, expected := wantFuncs[name]
			tag, known := funcTags[member]
			if present != expected || present && (!known || tag != want) {
				t.Fatalf("function %q: present=%v tag=%d, want %v/%d for %+v", name, present, tag, expected, want, entries)
			}
			funcs[key] = "-"
			if present {
				funcs[key] = strconv.Itoa(tag)
			}
		}
		var survivors []string
		for id := 1; id < len(cleanupTypeNames); id++ {
			received, present := r.types[cleanupTypeNames[id]]
			if present != keep[id] || present && received != types[id] {
				t.Fatalf("unexpected remnant for %d: %+v", id, entries)
			}
			if present {
				survivors = append(survivors, strconv.Itoa(id))
			}
		}
		gotValues := make([]string, len(r.values))
		for i, v := range r.values {
			gotValues[i] = strconv.Itoa(valueTags[v])
		}
		fmt.Fprintf(out, "%d %d %d", all, dot, initial)
		for _, id := range order {
			x := byID[id]
			fmt.Fprintf(out, " -9 %d %d %d %d %d", id, x.declared, x.embedded, x.factories, x.methods)
		}
		fmt.Fprintf(out, "~%s:%s:%s\n", strings.Join(gotValues, ","), strings.Join(funcs, ","), strings.Join(survivors, ","))
	}
	emit(0, 0, 0, nil)
	emit(0, 0, 0, []cleanupTypeInput{{1, 0, 0, 1, 6}})
	emit(0, 0, 1, []cleanupTypeInput{{4, 0, 1, 3, 5}})
	emit(0, 0, 5, []cleanupTypeInput{{4, 0, 1, 0, 7}})
	emit(0, 1, 0, []cleanupTypeInput{{3, 0, 1, 7, 7}})
	emit(1, 1, 0, []cleanupTypeInput{{3, 0, 0, 7, 7}})
	emit(1, 0, 0, []cleanupTypeInput{{3, 1, 1, 7, 7}})
	emit(0, 0, 0, []cleanupTypeInput{{3, 1, 1, 7, 7}})
	emit(0, 0, 0, []cleanupTypeInput{{4, 0, 0, 7, 7}})
	emit(0, 1, 0, []cleanupTypeInput{{5, 0, 0, 7, 7}})
	emit(0, 1, 2, []cleanupTypeInput{{4, 0, 0, 1, 6}, {5, 0, 0, 3, 7}})
	emit(0, 0, 0, []cleanupTypeInput{{1, 1, 0, 7, 7}, {4, 1, 0, 7, 7}})
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			var entries []cleanupTypeInput
			for id := 1; id < len(cleanupTypeNames); id++ {
				if rng.IntN(2) == 0 {
					entries = append(entries, cleanupTypeInput{id, rng.IntN(2), rng.IntN(2), rng.IntN(8), rng.IntN(8)})
				}
			}
			emit(rng.IntN(2), rng.IntN(2), rng.IntN(8), entries)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
