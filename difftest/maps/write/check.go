package main

import (
	"bytes"
	"fmt"
	"log"
	"maps"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type entry struct{ key, value int }
type namedMap map[int]int

func materialize(entries []entry, nilMap bool) namedMap {
	if nilMap {
		return nil
	}
	out := make(namedMap)
	for _, e := range entries {
		out[e.key] = e.value
	}
	return out
}

func render(dst namedMap, panicked bool, mode int) string {
	state := "ok"
	if panicked {
		state = "panic"
		if mode == 2 {
			return state
		}
	}
	if dst == nil {
		return state + " nil"
	}
	var out strings.Builder
	fmt.Fprint(&out, state, " map")
	for _, k := range slices.Sorted(maps.Keys(dst)) {
		fmt.Fprintf(&out, " %d:%d", k, dst[k])
	}
	return out.String()
}

func actual(mode int, dst namedMap, entries []entry, fails bool) (result string) {
	defer func() { result = render(dst, recover() != nil, mode) }()
	seq := func(yield func(int, int) bool) {
		for _, e := range entries {
			if !yield(e.key, e.value) {
				return
			}
		}
		if fails {
			panic("fixture producer")
		}
	}
	switch mode {
	case 0:
		maps.Copy(dst, materialize(entries, false))
	case 1:
		maps.Insert(dst, seq)
	case 2:
		dst = maps.Collect(seq)
	}
	return
}

func main() {
	var input bytes.Buffer
	var expected []string
	add := func(mode int, dst, src []entry, nilMap, fails bool) {
		count := len(dst)
		if nilMap {
			count = -1
		}
		fmt.Fprintf(&input, "%d %d %d", mode, count, boolWord(fails))
		for _, group := range [][]entry{dst, src} {
			for _, e := range group {
				fmt.Fprintf(&input, " %d %d", e.key, e.value)
			}
		}
		input.WriteByte('\n')
		stored := materialize(dst, nilMap)
		if mode == 2 {
			stored = make(namedMap)
		}
		panicked := fails && mode != 0 || stored == nil && len(src) > 0
		if stored != nil {
			for _, e := range src {
				stored[e.key] = e.value
			}
		}
		want := render(stored, panicked, mode)
		if got := actual(mode, materialize(dst, nilMap), src, fails); got != want {
			log.Fatalf("mode %d: Go=%q want=%q (dst %v, src %v, nil=%t, fails=%t)", mode, got, want, dst, src, nilMap, fails)
		}
		expected = append(expected, want)
	}
	for mode := range 3 {
		for _, src := range [][]entry{nil, {{1, -1}}, {{1, 0}, {2, -4}}, {{2, 1}, {2, 8}}} {
			for _, fails := range []bool{false, true} {
				add(mode, nil, src, true, fails)
				add(mode, []entry{{1, 7}, {4, 9}}, src, false, fails)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20_000 {
			dst := make([]entry, random.IntN(9))
			src := make([]entry, random.IntN(9))
			for i := range dst {
				dst[i] = entry{i, random.IntN(81) - 40}
			}
			for i := range src {
				src[i] = entry{random.IntN(13) - 2, random.IntN(81) - 40}
			}
			nilMap := len(dst) == 0 && random.IntN(2) == 0
			fails := random.IntN(4) == 0
			for mode := range 3 {
				add(mode, dst, src, nilMap, fails)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-maps-write", len(expected), &input) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q want=%q", i, got, expected[i])
		}
	}
	fmt.Printf("maps.Copy, Insert and Collect agreed on %d cases each\n", len(expected)/3)
}

func boolWord(value bool) int {
	if value {
		return 1
	}
	return 0
}
