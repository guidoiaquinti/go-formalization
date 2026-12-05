package cformat

import (
	"bytes"
	"fmt"
	"internal/coverage"
	"math"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanCformatState(t *testing.T) {
	type operation struct {
		kind, pkg, file, unit int
		count                 uint32
	}
	pkgName := func(code int) string {
		if code == 0 {
			return ""
		}
		return "p" + strconv.Itoa(code)
	}
	pkgCode := func(name string) int {
		if name == "" {
			return 0
		}
		n, err := strconv.Atoi(strings.TrimPrefix(name, "p"))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	var rows bytes.Buffer
	observe := func(mode coverage.CounterMode, script []operation) {
		t.Helper()
		fm := NewFormatter(mode)
		if fm == nil || fm.cm != mode || fm.pm == nil || len(fm.pm) != 0 || fm.pkg != "" || fm.p != nil {
			t.Fatalf("unexpected NewFormatter(%d) result: %+v", mode, fm)
		}
		fmt.Fprint(&rows, uint8(mode))
		panics := 0
		for _, op := range script {
			fmt.Fprintf(&rows, " %d %d %d %d %d", op.kind, op.pkg, op.file, op.unit, op.count)
			if op.kind == 0 {
				name := pkgName(op.pkg)
				previous := fm.pm[name]
				fm.SetPackage(name)
				if fm.pkg != name || fm.p != fm.pm[name] || previous != nil && previous != fm.p {
					t.Fatalf("SetPackage(%q) selected the wrong package", name)
				}
				continue
			}
			code := uint32(op.unit)
			unit := coverage.CoverableUnit{
				StLine: 1 + code/16%2, EnLine: 3 + code/8%2, StCol: 1 + code/4%2,
				EnCol: 1 + code/2%2, NxStmts: 1 + code%2, Parent: code % 3,
			}
			func() {
				defer func() {
					if got := recover(); got != nil {
						if fm.p != nil || got != "AddUnit invoked before SetPackage" {
							panic(got)
						}
						panics++
					}
				}()
				fm.AddUnit(strconv.Itoa(op.file), strconv.Itoa(op.unit%3), code%2 != 0, unit, op.count)
			}()
		}
		fmt.Fprintf(&rows, "|%d,%d,%d [", uint8(fm.cm), pkgCode(fm.pkg), panics)
		var names []string
		for name := range fm.pm {
			names = append(names, name)
		}
		slices.Sort(names)
		for index, name := range names {
			if index > 0 {
				rows.WriteByte(';')
			}
			p := fm.pm[name]
			fmt.Fprintf(&rows, "%d:", pkgCode(name))
			for id, fn := range p.funcs {
				if id > 0 {
					rows.WriteByte('/')
				}
				if actual, ok := p.funcTable[fn]; !ok || actual != uint32(id) {
					t.Fatalf("function lookup mismatch: %v, index %d", fn, id)
				}
				fmt.Fprintf(&rows, "%s,%s,%t", fn.file, fn.fname, fn.lit)
			}
			if len(p.funcs) != len(p.funcTable) {
				t.Fatal("invalid function table size")
			}
			rows.WriteByte(':')
			var units []extcu
			for u := range p.unitTable {
				units = append(units, u)
			}
			p.sortUnits(units)
			for index, u := range units {
				if index > 0 {
					rows.WriteByte('/')
				}
				fmt.Fprintf(&rows, "%d,%d,%d,%d,%d,%d,%d,%d", u.fnfid, u.StLine, u.EnLine,
					u.StCol, u.EnCol, u.NxStmts, u.Parent, p.unitTable[u])
			}
		}
		rows.WriteString("]\n")
	}
	set := func(pkg int) operation { return operation{pkg: pkg} }
	add := func(file, unit int, count uint32) operation {
		return operation{kind: 1, file: file, unit: unit, count: count}
	}
	for _, c := range []struct {
		mode coverage.CounterMode
		ops  []operation
	}{
		{0, nil}, {1, []operation{add(0, 0, 1)}}, {2, []operation{set(0), add(0, 0, 1)}},
		{1, []operation{set(1), add(0, 0, 0), add(0, 0, math.MaxUint32)}},
		{2, []operation{set(1), add(0, 0, math.MaxUint32), add(0, 0, 2)}},
		{3, []operation{set(1), add(1, 0, 4), set(2), add(1, 0, 1), set(1), add(1, 0, 2), set(0)}},
		{1, []operation{set(1), add(2, 31, 1), add(0, 9, 10), add(0, 7, 0), add(0, 8, 2)}},
		{4, []operation{set(1), add(1, 1, 1), add(1, 1, 1)}},
	} {
		observe(c.mode, c.ops)
	}
	counts := []uint32{0, 1, 2, math.MaxUint32, math.MaxUint32 - 1}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			script := make([]operation, random.Intn(19))
			for i := range script {
				if random.Intn(4) == 0 {
					script[i] = set(random.Intn(4))
					continue
				}
				count := counts[random.Intn(len(counts))]
				if i%3 == 0 {
					count = random.Uint32()
				}
				script[i] = add(random.Intn(3), random.Intn(32), count)
			}
			observe(coverage.CounterMode(random.Intn(7)), script)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CFORMAT_STATE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
