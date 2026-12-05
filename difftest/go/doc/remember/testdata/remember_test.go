package doc

import (
	"bufio"
	"fmt"
	"go/ast"
	"math/rand/v2"
	"os"
	"testing"
)

//go:noinline
func goLeanRememberAppend(slice []*ast.InterfaceType) []*ast.InterfaceType {
	return append(slice, nil)
}

func TestGoLeanRemember(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_REMEMBER_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	// mode: nil receiver, nil map, missing key, stored nil, stored view.
	run := func(mode, off, n, c, id int, key string) {
		arena := make([]*ast.InterfaceType, 8)
		ids := map[*ast.InterfaceType]int{nil: 0}
		byID := []*ast.InterfaceType{nil}
		for i := range 9 {
			typ := new(ast.InterfaceType)
			ids[typ] = i + 1
			byID = append(byID, typ)
			if i < 8 {
				arena[i] = typ
			}
		}
		var r *reader
		var saved map[string][]*ast.InterfaceType
		if mode > 0 {
			r = new(reader)
		}
		other := key + "\xff"
		if mode >= 2 {
			saved = map[string][]*ast.InterfaceType{other: arena[:]}
			r.fixmap = saved
			if mode == 3 {
				saved[key] = nil
			}
			if mode == 4 {
				saved[key] = arena[off : off+n : off+c]
			}
		}
		capArg := 0
		if mode != 4 {
			n, c = 0, 0
		}
		if n == c {
			capArg = cap(goLeanRememberAppend(saved[key]))
		}
		fmt.Fprintf(w, "%d %d %d %d %d %d", mode, off, n, c, id, capArg)
		for i := range len(key) {
			fmt.Fprintf(w, " %d", key[i])
		}
		panicked := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			r.remember(key, byID[id])
			return
		}()
		if panicked {
			fmt.Fprintln(w, "~panic")
			return
		}
		dst, exists := r.fixmap[key]
		otherSlice, otherExists := r.fixmap[other]
		if !exists || len(dst) == 0 || dst[len(dst)-1] != byID[id] || otherExists != (mode >= 2) ||
			(otherExists && (len(otherSlice) != len(arena) || &otherSlice[0] != &arena[0])) {
			t.Fatal("invalid destination or unrelated key")
		}
		if saved != nil && &saved[key][0] != &dst[0] {
			t.Fatal("map identity changed")
		}
		backing, offset := 2, 0
		if off < len(arena) && &dst[0] == &arena[off] {
			backing, offset = 1, off
		}
		fmt.Fprintf(w, "~%d:%d:%d:%d", backing, offset, len(dst), cap(dst))
		for _, typ := range dst[:cap(dst)] {
			fmt.Fprintf(w, ":%d", ids[typ])
		}
		for _, typ := range arena {
			fmt.Fprintf(w, ":%d", ids[typ])
		}
		fmt.Fprintln(w)
	}
	run(0, 0, 0, 0, 0, "")
	run(1, 0, 0, 0, 0, "")
	run(2, 0, 0, 0, 9, "a")
	run(3, 0, 0, 0, 1, "\xff")
	run(4, 8, 0, 0, 9, "\x00")
	run(4, 2, 2, 2, 1, "z")
	run(4, 2, 2, 4, 0, "z")
	run(4, 0, 0, 8, 9, "")
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			off := rng.IntN(9)
			c := rng.IntN(9 - off)
			n := rng.IntN(c + 1)
			key := make([]byte, rng.IntN(9))
			for i := range key {
				key[i] = byte(rng.Uint32())
			}
			run(rng.IntN(5), off, n, c, rng.IntN(10), string(key))
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
