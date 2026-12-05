package types

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanTypesContextUpdate(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_TYPES_CONTEXT_UPDATE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	pkg := NewPackage("probe/context-update", "probe")
	named := NewNamed(NewTypeName(1, pkg, "Named", nil), NewSlice(Typ[Int]), nil)
	i, s := Typ[Int], Typ[String]
	type fixture struct {
		entry ctxtEntry
		class int
	}
	// Type classes below are fixed by the constructors, separately from
	// cache keys and instance pointer identities.
	create := func(kind int) fixture {
		switch kind {
		case 0:
			return fixture{ctxtEntry{named, []Type{i, s}, NewSlice(i)}, 0}
		case 1:
			return fixture{ctxtEntry{i, []Type{s, i}, NewSlice(i)}, 0}
		case 2:
			return fixture{ctxtEntry{named, []Type{i, s}, NewSlice(s)}, 1}
		case 3:
			return fixture{ctxtEntry{s, nil, NewArray(i, 2)}, 2}
		default:
			return fixture{ctxtEntry{named, []Type{}, named}, 3}
		}
	}
	identities := map[Type]int{}
	identity := func(value Type) int {
		if id, ok := identities[value]; ok {
			return id
		}
		id := len(identities) + 1
		identities[value] = id
		return id
	}
	add := func(seed [2][]fixture, hash int, candidate fixture) {
		t.Helper()
		ctx := NewContext()
		expected := seed
		classes := map[Type]int{}
		for h, bucket := range seed {
			for _, w := range bucket {
				key := strconv.Itoa(h)
				ctx.typeMap[key] = append(ctx.typeMap[key], w.entry)
				classes[w.entry.instance] = w.class
			}
		}
		input := candidate.entry
		candidateID := -1
		var want Type
		if input.instance != nil {
			candidateID = identity(input.instance)
			classes[input.instance] = candidate.class
			for _, entry := range seed[hash] {
				if entry.class == candidate.class {
					want = entry.entry.instance
					break
				}
			}
			if want == nil {
				want = input.instance
				expected[hash] = append(slices.Clone(seed[hash]), candidate)
			}
		}
		var got Type
		var raised any
		func() {
			defer func() { raised = recover() }()
			got = ctx.update(strconv.Itoa(hash), input.orig, input.targs, input.instance)
		}()
		decision := "panic"
		if candidateID < 0 {
			msg, ok := raised.(string)
			if !ok || !strings.HasSuffix(msg, "/go/types/context.go:112: assertion failed") {
				t.Fatalf("nil instance: got %T %v", raised, raised)
			}
		} else {
			if raised != nil || got != want {
				t.Fatalf("update returned %v at %p, panic %v, want %v at %p", got, got, raised, want, want)
			}
			decision = strconv.Itoa(identity(got))
		}
		originID := identity(input.orig)
		fmt.Fprintf(rows, "%d %d %d %d %d", hash, candidateID, candidate.class, originID, len(input.targs))
		for _, arg := range input.targs {
			fmt.Fprintf(rows, " %d", identity(arg))
		}
		for h, bucket := range seed {
			for _, w := range bucket {
				e := w.entry
				fmt.Fprintf(rows, " %d %d %d %d %d", h, identity(e.orig), identity(e.instance), w.class, len(e.targs))
				for _, arg := range e.targs {
					fmt.Fprintf(rows, " %d", identity(arg))
				}
			}
		}
		fmt.Fprintf(rows, "|%s", decision)
		for h, wantBucket := range expected {
			actual := ctx.typeMap[strconv.Itoa(h)]
			if len(actual) != len(wantBucket) {
				t.Fatalf("bucket %d length %d, want %d", h, len(actual), len(wantBucket))
			}
			rendered := make([]string, len(actual))
			for j, e := range actual {
				wantEntry := wantBucket[j].entry
				if e.instance != wantEntry.instance || e.orig != wantEntry.orig ||
					(e.targs == nil) != (wantEntry.targs == nil) || !slices.Equal(e.targs, wantEntry.targs) {
					t.Fatalf("bucket %d row %d: changed metadata or order", h, j)
				}
				if len(e.targs) > 0 && &e.targs[0] != &wantEntry.targs[0] {
					t.Fatalf("bucket %d row %d: argument slice backing changed", h, j)
				}
				args := make([]string, len(e.targs))
				for index, arg := range e.targs {
					args[index] = strconv.Itoa(identity(arg))
				}
				rendered[j] = fmt.Sprintf("%d,%d,%d,%s", identity(e.orig), identity(e.instance), classes[e.instance], strings.Join(args, "."))
			}
			fmt.Fprintf(rows, ":%s", strings.Join(rendered, ";"))
		}
		fmt.Fprintln(rows)
	}
	var visit func([]int, int)
	visit = func(sequence []int, remaining int) {
		if remaining > 0 {
			for kind := range 5 {
				visit(append(sequence, kind), remaining-1)
			}
			return
		}
		for hash := range 2 {
			seed := [2][]fixture{}
			for _, kind := range sequence {
				seed[hash] = append(seed[hash], create(kind))
			}
			seed[1-hash] = []fixture{create(1), create(2)}
			for candidate := range 5 {
				add(seed, hash, create(candidate))
			}
			add(seed, hash, fixture{ctxtEntry{named, []Type{i}, nil}, 0})
		}
	}
	for length := range 4 {
		visit(nil, length)
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
