package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

// These are the non-identity orbits that exercise the important dispatch
// differences. The I variants are singleton orbits despite their case mappings.
var known = map[rune]rune{
	'A': 'a', 'a': 'A', 'K': 'k', 'k': 0x212a, 0x212a: 'K',
	0x130: 0x130, 0x131: 0x131, 0x1c4: 0x1c5, 0x1c5: 0x1c6, 0x1c6: 0x1c4,
	0x10400: 0x10428, 0x10428: 0x10400, 0xd800: 0xd800,
}

func cases() []rune {
	boundaries := map[rune]bool{
		math.MinInt32: true, -2: true, -1: true, unicode.MaxASCII + 1: true,
		0xd7ff: true, 0xdfff: true, 0xe000: true, 0xfffd: true, 0xffff: true,
		0x10000: true, unicode.MaxRune: true, unicode.MaxRune + 1: true, math.MaxInt32: true,
	}
	for r := range known {
		boundaries[r] = true
	}
	for r := rune(0); r <= unicode.MaxASCII; r++ {
		boundaries[r] = true
	}
	for _, span := range unicode.CaseRanges {
		lo, hi := rune(span.Lo), rune(span.Hi)
		boundaries[lo-1], boundaries[hi+1] = true, true
		for r := lo; r <= hi; r++ {
			boundaries[r] = true
		}
	}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if unicode.SimpleFold(r) != r {
			boundaries[r] = true
		}
	}
	list := make([]rune, 0, len(boundaries)+60_000)
	for r := range boundaries {
		list = append(list, r)
	}
	slices.Sort(list)
	return list
}

// The documented orbit visits each member in ascending order before wrapping.
func orderedOrbit(start rune) error {
	visited := map[rune]bool{start: true}
	current := start
	descents := 0
	for {
		next := unicode.SimpleFold(current)
		if next < 0 || unicode.MaxRune < next || next == current {
			return fmt.Errorf("orbit of %#x did not close at its start: %#x -> %#x", start, current, next)
		}
		if next < current {
			descents++
		}
		if next == start && descents == 1 {
			return nil
		}
		if visited[next] || descents > 1 {
			return fmt.Errorf("orbit of %#x is not ordered: %#x -> %#x", start, current, next)
		}
		visited[next] = true
		current = next
	}
}

func run() error {
	inputs := cases()
	fixed := len(inputs)
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 10_000 {
			inputs = append(inputs, rune(random.IntN(unicode.MaxRune+1)), rune(random.Uint32()))
		}
	}
	var input bytes.Buffer
	for _, r := range inputs {
		fmt.Fprintln(&input, r)
	}
	rows := check.LeanRows("godiff-unicode-simple-fold", len(inputs), &input)
	nonidentity := 0
	for i, r := range inputs {
		got := unicode.SimpleFold(r)
		if want, ok := known[r]; ok && got != want {
			return fmt.Errorf("Go SimpleFold(%#x) = %#x, want %#x", r, got, want)
		}
		if (r < 0 || r > unicode.MaxRune) && got != r {
			return fmt.Errorf("Go SimpleFold(%#x) changed an out-of-range rune to %#x", r, got)
		}
		if i < fixed && got != r {
			nonidentity++
			if err := orderedOrbit(r); err != nil {
				return err
			}
		}
		if want := fmt.Sprintf("%d %d", got, got); rows[i] != want {
			return fmt.Errorf("SimpleFold(%#x) = %#x, Lean source and packed reference returned %q", r, got, rows[i])
		}
	}
	fmt.Printf("Unicode %s: %d runes agreed, including %d deterministic cases and all %d nonidentity successors, across PCG seeds (17,0), (103,0), (2027,0)\n",
		unicode.Version, len(inputs), fixed, nonidentity)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
