package cformat

import (
	"bytes"
	"fmt"
	"internal/coverage"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCformatEmit(t *testing.T) {
	var rows bytes.Buffer
	escape := strings.NewReplacer("\t", "<T>", "\n", "<N>").Replace
	bit := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	pkgName := func(id int) string { return "p" + strconv.Itoa(id) }
	pkgID := func(s string) int {
		id, err := strconv.Atoi(strings.TrimPrefix(s, "p"))
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	num := func(s string) int {
		value, err := strconv.Atoi(s)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	capture := func(call func(*strings.Builder) error, allowPanic bool) (result string) {
		t.Helper()
		defer func() {
			if p := recover(); p != nil {
				if !allowPanic || p != "internal error, counter mode unset" {
					panic(p)
				}
				result = "panic"
			}
		}()
		var out strings.Builder
		if err := call(&out); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	observe := func(f *Formatter, selection []string, aggregate, note, withSuffix bool) {
		t.Helper()
		fmt.Fprintf(&rows, "%d %d %d %d %d %d", uint8(f.cm), bit(note), bit(aggregate), bit(withSuffix), len(selection), len(f.pm))
		for _, name := range selection {
			fmt.Fprintf(&rows, " %d", pkgID(name))
		}
		var names []string
		for name := range f.pm {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			pkg := f.pm[name]
			fmt.Fprintf(&rows, " %d %d %d", pkgID(name), len(pkg.funcs), len(pkg.unitTable))
			for _, fn := range pkg.funcs {
				fmt.Fprintf(&rows, " %d %d %d", num(fn.file), num(fn.fname), bit(fn.lit))
			}
			var units []extcu
			for unit := range pkg.unitTable {
				units = append(units, unit)
			}
			// Snapshot in a reproducible order independent of the emitter's sort.
			slices.SortFunc(units, func(a, b extcu) int { return int(b.StLine) - int(a.StLine) })
			for _, u := range units {
				fmt.Fprintf(&rows, " %d %d %d %d %d %d %d %d", u.fnfid, u.StLine, u.EnLine, u.StCol, u.EnCol, u.NxStmts, u.Parent, pkg.unitTable[u])
			}
		}
		textual := capture(func(w *strings.Builder) error { return f.EmitTextual(slices.Clone(selection), w) }, f.cm == 0)
		funcs := capture(func(w *strings.Builder) error { return f.EmitFuncs(w) }, f.cm == 0)
		if f.cm == 0 && (textual != "panic" || funcs != "panic") {
			t.Fatal("invalid mode should panic")
		}
		suffix := ""
		if withSuffix {
			suffix = " in sample"
		}
		percent := capture(func(w *strings.Builder) error {
			return f.EmitPercent(w, slices.Clone(selection), suffix, note, aggregate)
		}, false)
		fmt.Fprintf(&rows, "|[%s] [%s] [%s]\n", escape(textual), escape(percent), strings.Join(strings.Fields(funcs), " "))
	}
	for i := range 8 {
		f := NewFormatter(coverage.CounterMode(i % 4))
		if i >= 2 {
			f.SetPackage("p1")
		}
		if i >= 4 {
			f.AddUnit("0", "0", false, coverage.CoverableUnit{StLine: 1, EnLine: 1, NxStmts: 1}, 1)
			f.AddUnit("0", "1", true, coverage.CoverableUnit{StLine: 2, EnLine: 2, NxStmts: 31}, 0)
		}
		var selection []string
		if i%2 == 0 {
			selection = []string{"p2", "p1", "p1"}
		}
		observe(f, selection, i%2 == 0, i%3 == 0, i%2 != 0)
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			f := NewFormatter(coverage.CounterMode(random.Intn(7)))
			for pkg := range random.Intn(4) {
				f.SetPackage(pkgName(pkg + 1))
				for position := range random.Intn(12) {
					line := position + 1
					file, name := strconv.Itoa(random.Intn(3)), strconv.Itoa(random.Intn(4))
					f.AddUnit(file, name, random.Intn(3) == 0, coverage.CoverableUnit{
						StLine: uint32(line), EnLine: uint32(line + 1), StCol: 1, EnCol: 5, NxStmts: uint32(random.Intn(64)),
					}, uint32(random.Intn(3)))
				}
			}
			var selection []string
			for range random.Intn(6) {
				selection = append(selection, pkgName(1+random.Intn(5)))
			}
			observe(f, selection, random.Intn(2) == 0, random.Intn(2) == 0, random.Intn(2) == 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CFORMAT_EMIT_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
