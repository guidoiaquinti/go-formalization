package cmerge

import (
	"fmt"
	"internal/coverage"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanCmergeMode(t *testing.T) {
	var rows strings.Builder
	bit := func(value bool) int {
		if value {
			return 1
		}
		return 0
	}
	render := func(m *Merger) {
		if m.Mode() != m.cmode || m.Granularity() != m.cgran {
			t.Fatal("getter differs from stored field")
		}
		fmt.Fprintf(&rows, "%d %d %d %t", m.Mode(), m.Granularity(), m.policy, m.overflow)
	}
	observe := func(oldMode, newMode coverage.CounterMode, oldGran, newGran coverage.CounterGranularity,
		policy ModeMergePolicy, overflow bool) {
		m := Merger{cmode: oldMode, cgran: oldGran, overflow: overflow}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|", oldMode, oldGran, newMode, newGran, policy, bit(overflow))
		render(&m)
		rows.WriteString(" / ")
		m.SetModeMergePolicy(policy)
		render(&m)
		rows.WriteString(" / ")
		const file = "fixture.meta"
		code := 0
		var want string
		switch {
		case oldMode == coverage.CtrModeInvalid:
		case oldGran != newGran:
			code = 1
			want = fmt.Sprintf("counter granularity clash while reading meta-data file %s: previous file had %s, new file has %s", file, oldGran, newGran)
		case oldMode != newMode && policy == ModeMergeStrict:
			code = 2
			want = fmt.Sprintf("counter mode clash while reading meta-data file %s: previous file had %s, new file has %s", file, oldMode, newMode)
		}
		err := m.SetModeAndGranularity(file, newMode, newGran)
		if (err != nil) != (code != 0) || (err != nil && err.Error() != want) {
			t.Fatalf("mode %d→%d granularity %d→%d policy %d: error=%v want %q", oldMode, newMode, oldGran, newGran, policy, err, want)
		}
		fmt.Fprintf(&rows, "%d ", code)
		render(&m)
		rows.WriteString(" / ")
		m.ResetModeAndGranularity()
		render(&m)
		rows.WriteByte('\n')
	}
	for a := range 8 {
		for b := range 8 {
			for g := range 4 {
				for h := range 4 {
					for _, policy := range []ModeMergePolicy{0, 1, 255} {
						observe(coverage.CounterMode(a), coverage.CounterMode(b), coverage.CounterGranularity(g), coverage.CounterGranularity(h), policy, false)
						observe(coverage.CounterMode(a), coverage.CounterMode(b), coverage.CounterGranularity(g), coverage.CounterGranularity(h), policy, true)
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			a, b := coverage.CounterMode(random.Uint32()), coverage.CounterMode(random.Uint32())
			g, h := coverage.CounterGranularity(random.Uint32()), coverage.CounterGranularity(random.Uint32())
			if j%2 == 0 {
				h = g
			}
			if j%3 == 0 {
				a = 0
			}
			observe(a, b, g, h, ModeMergePolicy(random.Uint32()), j%2 != 0)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_CMERGE_MODE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
