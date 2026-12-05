package doc

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
)

func TestGoLeanCollectValues(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COLLECT_VALUES_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	run := func(mode int, keys []string, codes []int, rows ...[]int) {
		fmt.Fprintf(w, "%d %d", mode, len(keys))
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
		for i, key := range keys {
			code := codes[i]
			fmt.Fprintf(w, " %d %d", code, len(key))
			for j := range len(key) {
				fmt.Fprintf(w, " %d", key[j])
			}
			if old != nil && code != 0 {
				old[key] = code == 2
				want[key] = code == 2
			}
		}
		var values []*Value
		originals := make([][]string, len(rows))
		var wantPanic bool
		for i, row := range rows {
			fmt.Fprint(w, " -9")
			if row == nil {
				fmt.Fprint(w, " -1")
				values = append(values, nil)
				wantPanic = true
				continue
			}
			names := make([]string, 0, len(row))
			for _, id := range row {
				fmt.Fprintf(w, " %d", id)
				names = append(names, keys[id])
			}
			originals[i] = slices.Clone(names)
			values = append(values, &Value{Names: names, Doc: "ignored"})
			if !wantPanic && len(names) > 0 {
				if mode != 2 {
					wantPanic = true
				} else {
					for _, name := range names {
						want[name] = true
					}
				}
			}
		}
		valuePointers := slices.Clone(values)
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			pkg.collectValues(values)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		if !slices.Equal(values, valuePointers) {
			t.Fatal("value pointer list changed")
		}
		for i, value := range values {
			if value != nil && (!slices.Equal(value.Names, originals[i]) || value.Doc != "ignored") {
				t.Fatal("value changed")
			}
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
			t.Fatal("unexpected symbol map length")
		}
		for name, expected := range want {
			value, present := pkg.syms[name]
			if !present || value != expected {
				t.Fatalf("symbol %q disagrees", name)
			}
		}
		probe := "map-identity"
		for slices.Contains(keys, probe) {
			probe += "!"
		}
		old[probe] = true
		if !pkg.syms[probe] {
			t.Fatal("original map replaced")
		}
		delete(old, probe)
		fmt.Fprintf(w, "~%s:", status)
		for i, key := range keys {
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
	fixed := []string{"", "_", "T", "t", "\xff\x00", "é"}
	initial := []int{1, 2, 0, 1, 1, 2}
	none := []int{}
	run(0, fixed, initial)
	run(1, fixed, initial, none, none)
	run(0, fixed, initial, none, nil, []int{0})
	run(0, fixed, initial, none, []int{0})
	run(1, fixed, initial, none, []int{0})
	run(2, fixed, initial)
	run(2, fixed, initial, nil, []int{0, 2, 3})
	run(2, fixed, initial, []int{0, 2, 4, 0}, nil, []int{3})
	run(2, fixed, initial, []int{0, 2, 4, 0}, none, []int{3})
	run(2, fixed, initial, []int{1, 2, 3, 4, 5, 0})
	run(2, fixed, initial, []int{1}, []int{1}, []int{1})
	run(2, []string{}, []int{}, none)
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			keys := append([]string(nil), fixed[:2]...)
			for len(keys) < 6 {
				raw := make([]byte, 1+rng.IntN(10))
				for i := range raw {
					raw[i] = byte(rng.Uint32())
				}
				if key := string(raw); !slices.Contains(keys, key) {
					keys = append(keys, key)
				}
			}
			codes := make([]int, len(keys))
			for i := range codes {
				codes[i] = rng.IntN(3)
			}
			values := make([][]int, rng.IntN(8))
			for i := range values {
				if rng.IntN(5) == 0 {
					continue
				}
				values[i] = make([]int, rng.IntN(5))
				for j := range values[i] {
					values[i][j] = rng.IntN(len(keys))
				}
			}
			run(rng.IntN(3), keys, codes, values...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
