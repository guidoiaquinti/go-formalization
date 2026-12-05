package doc

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
)

func leanFuncSymbol(f *Func) string {
	if f.Recv == "" {
		return f.Name
	}
	qualified := f.Recv
	if qualified[0] == '*' {
		qualified = qualified[1:]
	}
	qualified, _, _ = strings.Cut(qualified, "[")
	return qualified + "." + f.Name
}

func TestGoLeanCollectFuncs(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_DOC_COLLECT_FUNCS_ROWS"))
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
	run := func(mode, initial int, funcs ...*Func) {
		keys := []string{"", "_", "unrelated", "\xff"}
		for _, f := range funcs {
			if f == nil {
				continue
			}
			for _, candidate := range []string{f.Name, leanFuncSymbol(f), f.Recv + "." + f.Name} {
				if !slices.Contains(keys, candidate) {
					keys = append(keys, candidate)
				}
			}
		}
		fmt.Fprintf(w, "%d %d %d", mode, len(keys), len(funcs))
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
			code := (initial + i) % 3
			fmt.Fprintf(w, " %d", code)
			field(key)
			if old != nil && code != 0 {
				old[key] = code == 2
				want[key] = code == 2
			}
		}
		wantPanic := false
		original := slices.Clone(funcs)
		retained := make([]Func, len(funcs))
		for i, f := range funcs {
			if f == nil {
				fmt.Fprint(w, " 0")
				wantPanic = true
				continue
			}
			retained[i] = *f
			fmt.Fprint(w, " 1")
			field(f.Name)
			field(f.Recv)
			if !wantPanic {
				if mode != 2 {
					wantPanic = true
				} else {
					want[leanFuncSymbol(f)] = true
				}
			}
		}
		failed := func() (failed bool) {
			defer func() { failed = recover() != nil }()
			pkg.collectFuncs(funcs)
			return
		}()
		if failed != wantPanic {
			t.Fatalf("panic=%v want %v", failed, wantPanic)
		}
		if !slices.Equal(funcs, original) {
			t.Fatal("function list mutated")
		}
		for i, f := range funcs {
			if f != nil && (f.Name != retained[i].Name || f.Recv != retained[i].Recv || f.Orig != retained[i].Orig || f.Decl != retained[i].Decl) {
				t.Fatal("function fields mutated")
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
			t.Fatalf("symbol count got %d want %d", len(pkg.syms), len(want))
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
	funcWith := func(recv, name string) *Func { return &Func{Name: name, Recv: recv, Orig: "ignored"} }
	run(0, 0)
	run(1, 1)
	run(0, 2, funcWith("", "F"))
	run(1, 0, funcWith("*Type[T]", "F"))
	run(2, 1, nil, funcWith("", "F"))
	run(2, 2, funcWith("", ""), funcWith("", "F"))
	run(2, 0, funcWith("Type", "F"), funcWith("*Type[T]", "F"))
	run(2, 1, funcWith("**Type[T][U]", "F"), funcWith("*Type[T]", "F"))
	run(2, 2, funcWith("*", "F"), funcWith("[T]", "F"), funcWith("", ".F"))
	run(2, 0, funcWith("\x00\xff[T]", "\xff"), nil, funcWith("Other", "G"))
	run(2, 1, funcWith("*[T]", ""), funcWith("*/pkg[T]", "."))
	run(2, 2, funcWith("Type [T]", "\x00"), funcWith("Type[", "_"))
	for _, seed := range []uint64{17, 2718, 65537} {
		rng := rand.New(rand.NewPCG(seed, 0))
		fragments := []string{"", "*", "**", "[", "[T]", "[[", "a", "*β", " ", ".", "_", "\x00", "\xff"}
		raw := func() string {
			var b strings.Builder
			for range rng.IntN(5) {
				if rng.IntN(3) == 0 {
					b.WriteByte(byte(rng.Uint32()))
				} else {
					b.WriteString(fragments[rng.IntN(len(fragments))])
				}
			}
			return b.String()
		}
		for range 20000 {
			funcs := make([]*Func, rng.IntN(8))
			for i := range funcs {
				if rng.IntN(9) == 0 {
					continue
				}
				if i > 0 && rng.IntN(5) == 0 {
					funcs[i] = funcs[rng.IntN(i)]
				} else {
					funcs[i] = funcWith(raw(), raw())
				}
			}
			run(rng.IntN(3), rng.IntN(3), funcs...)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
}
