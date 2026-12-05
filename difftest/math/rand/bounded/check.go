package main

import (
	"fmt"
	"log"
	"math/rand"
	randv2 "math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scriptedSource struct {
	width int
	words []uint64
	pulls int
}

func (s *scriptedSource) Seed(int64) { panic("unexpected Seed") }

func (s *scriptedSource) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(s)
	}
	return int64(s.words[index] << (63 - s.width))
}

func result(width int, bound int64, words []uint64) (value string, pulls int) {
	source := &scriptedSource{width: width, words: words}
	defer func() {
		if recover() != nil {
			value = "panic"
		}
		pulls = source.pulls
	}()
	r := rand.New(source)
	if width == 31 {
		return fmt.Sprint(r.Int31n(int32(bound))), source.pulls
	}
	return fmt.Sprint(r.Int63n(bound)), source.pulls
}

func contract(width int, bound int64, words []uint64) (string, int) {
	if bound <= 0 {
		return "panic", 0
	}
	n := uint64(bound)
	size := uint64(1) << width
	limit := size / n * n
	for i, word := range words {
		if word < limit {
			return fmt.Sprint(word % n), i + 1
		}
	}
	return "panic", len(words) + 1
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(width int, bound int64, words ...uint64) {
		want, wantPulls := contract(width, bound, words)
		if got, pulls := result(width, bound, words); got != want || pulls != wantPulls {
			log.Fatalf("width=%d n=%d words=%v: got (%s, %d), want (%s, %d)", width, bound, words, got, pulls, want, wantPulls)
		}
		fmt.Fprintf(&input, "%d %d", width, bound)
		for _, word := range words {
			fmt.Fprintf(&input, " %d", word)
		}
		input.WriteByte('\n')
		expected = append(expected, fmt.Sprintf("%s %d", want, wantPulls))
	}
	for _, width := range []int{31, 63} {
		size := uint64(1) << width
		max := size - 1
		add(width, -1, max)
		add(width, 0, max)
		add(width, 1, max)
		add(width, 2, max)
		add(width, 3, max, max-2)
		add(width, 3, max, max)
		add(width, 3)
		add(width, int64(max), max, max-1)
		add(width, int64(size/2+1), max, size/2)
		for _, seed := range []uint64{17, 103, 2027} {
			rng := randv2.New(randv2.NewPCG(seed, 0))
			for i := range 17_000 {
				n := 1 + rng.Uint64N(max)
				if i%8 == 0 {
					n = uint64(1) << rng.IntN(width-1)
				}
				a, b := rng.Uint64N(size), rng.Uint64N(size)
				if i%2 == 0 {
					a = max
				}
				add(width, int64(n), a, b, 0)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-rand-bounded", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Rand.Int31n and Rand.Int63n agreed on %d profiles each\n", len(expected)/2)
}
