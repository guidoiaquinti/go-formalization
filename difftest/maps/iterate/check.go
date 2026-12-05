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

type namedMap map[int]int
type pair struct{ k, v int }

func expected(m namedMap, limit int) string {
	n := min(len(m), limit)
	var out strings.Builder
	fmt.Fprintf(&out, "%d %d %d", n, n, n)
	if n == len(m) {
		var keys, values []int
		for k, v := range m {
			keys = append(keys, k)
			values = append(values, v)
		}
		slices.Sort(keys)
		slices.Sort(values)
		for _, k := range keys {
			fmt.Fprintf(&out, " %d:%d", k, m[k])
		}
		fmt.Fprint(&out, " |")
		for _, k := range keys {
			fmt.Fprintf(&out, " %d", k)
		}
		fmt.Fprint(&out, " |")
		for _, v := range values {
			fmt.Fprintf(&out, " %d", v)
		}
	}
	return out.String()
}

func actual(m namedMap, limit int) string {
	var entries []pair
	var keys, values []int
	seenKeys := make(map[int]bool)
	for k, v := range maps.All(m) {
		if want, ok := m[k]; !ok || want != v || seenKeys[k] {
			log.Fatalf("All yielded an invalid or repeated pair (%d, %d)", k, v)
		}
		seenKeys[k] = true
		entries = append(entries, pair{k, v})
		if len(entries) == limit {
			break
		}
	}
	clear(seenKeys)
	for k := range maps.Keys(m) {
		if _, ok := m[k]; !ok || seenKeys[k] {
			log.Fatalf("Keys yielded an invalid or repeated key %d", k)
		}
		seenKeys[k] = true
		keys = append(keys, k)
		if len(keys) == limit {
			break
		}
	}
	multiplicity := make(map[int]int)
	for _, v := range m {
		multiplicity[v]++
	}
	for v := range maps.Values(m) {
		if multiplicity[v] == 0 {
			log.Fatalf("Values yielded an invalid or extra value %d", v)
		}
		multiplicity[v]--
		values = append(values, v)
		if len(values) == limit {
			break
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%d %d %d", len(entries), len(keys), len(values))
	if len(m) <= limit {
		slices.SortFunc(entries, func(a, b pair) int { return a.k - b.k })
		slices.Sort(keys)
		slices.Sort(values)
		for _, e := range entries {
			fmt.Fprintf(&out, " %d:%d", e.k, e.v)
		}
		fmt.Fprint(&out, " |")
		for _, k := range keys {
			fmt.Fprintf(&out, " %d", k)
		}
		fmt.Fprint(&out, " |")
		for _, v := range values {
			fmt.Fprintf(&out, " %d", v)
		}
	}
	return out.String()
}

func main() {
	var input bytes.Buffer
	var wants []string
	add := func(m namedMap, limit int) {
		want := expected(m, limit)
		if got := actual(m, limit); got != want {
			log.Fatalf("map %v with limit %d: Go=%q, want %q", m, limit, got, want)
		}
		fmt.Fprint(&input, limit)
		for k, v := range m {
			fmt.Fprintf(&input, " %d %d", k, v)
		}
		input.WriteByte('\n')
		wants = append(wants, want)
	}
	for _, m := range []namedMap{nil, {}, {0: 0}, {-2: 3, 5: 3, 1: -9}} {
		for _, limit := range []int{1, 2, 3, 8} {
			add(m, limit)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20_000 {
			m := make(namedMap)
			for range random.IntN(21) {
				m[random.IntN(33)-16] = random.IntN(9) - 4
			}
			add(m, 1+random.IntN(22))
		}
	}
	for i, got := range check.LeanRows("godiff-maps-iterate", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("maps.All, Keys, and Values matched %d profiles each\n", len(wants))
}
