package rand_test

import (
	"fmt"
	"math"
	"math/rand"
	randv2 "math/rand/v2"
	"os"
	"strconv"
	"strings"
	"testing"
)

type intRangeSource struct {
	words []uint64
	pulls int
}

func (s *intRangeSource) Seed(int64) { panic("unexpected Seed") }

func (s *intRangeSource) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(s)
	}
	return int64(s.words[index])
}

func observed(mode int, bound int64, src *intRangeSource) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	r := rand.New(src)
	if mode == 0 {
		return fmt.Sprint(r.Intn(int(bound)))
	}
	return fmt.Sprint(rand.GoLeanInt31nScaled(r, int32(bound)))
}

func intRangeContract(mode int, bound int64, words []uint64) (string, int) {
	if bound <= 0 {
		return "panic", 0
	}
	n := uint64(bound)
	if mode == 1 {
		const scale = uint64(1) << 32
		threshold := scale - scale/n*n
		for i, word := range words {
			prod := (word >> 31) * n
			if prod%scale >= threshold {
				return fmt.Sprint(prod / scale), i + 1
			}
		}
		return "panic", len(words) + 1
	}
	width := 63
	if bound <= math.MaxInt32 {
		width = 31
	}
	size := uint64(1) << width
	limit := size / n * n
	for i, word := range words {
		word >>= 63 - width
		if word < limit {
			return fmt.Sprint(word % n), i + 1
		}
	}
	return "panic", len(words) + 1
}

func TestGoLeanIntRange(t *testing.T) {
	var rows strings.Builder
	const maxWord = math.MaxInt64
	add := func(mode int, bound int64, words ...uint64) {
		t.Helper()
		expect, pulls := intRangeContract(mode, bound, words)
		src := &intRangeSource{words: words}
		if got := observed(mode, bound, src); got != expect || src.pulls != pulls {
			t.Fatalf("mode=%d n=%d words=%v: got (%s, %d), want (%s, %d)", mode, bound, words, got, src.pulls, expect, pulls)
		}
		fmt.Fprintf(&rows, "%d %d", mode, bound)
		for _, word := range words {
			fmt.Fprintf(&rows, " %d", word)
		}
		fmt.Fprintf(&rows, "|%s %d\n", expect, pulls)
	}
	add(0, -1, maxWord)
	add(0, 0)
	add(0, 1, maxWord)
	add(0, 3, maxWord, maxWord)
	add(0, 3, maxWord, 0)
	add(0, math.MaxInt32, maxWord, 0)
	if strconv.IntSize == 64 {
		add(0, math.MaxInt32+1, maxWord)
		add(0, math.MaxInt64, maxWord, maxWord-1)
	} else {
		add(0, math.MaxInt32-1, maxWord)
		add(0, math.MaxInt32, maxWord, 1)
	}
	add(1, 1, maxWord)
	add(1, 2, maxWord)
	add(1, 3, 0, maxWord)
	add(1, 3, 0, 0)
	add(1, math.MaxInt32, maxWord)
	add(1, math.MaxInt32, 0, maxWord)
	add(1, 17)
	add(1, 17, 0, 0, maxWord)

	for _, seed := range []uint64{17, 103, 2027} {
		rng := randv2.New(randv2.NewPCG(seed, 0))
		for i := range 17_000 {
			words := []uint64{rng.Uint64() >> 1, rng.Uint64() >> 1, maxWord}
			bound := 1 + rng.Int64N(math.MaxInt32)
			if i%2 == 0 && strconv.IntSize == 64 {
				bound = 1 + rng.Int64N(math.MaxInt64)
			}
			add(0, bound, words[0], words[1], 0)
			if i%2 == 0 {
				words[0] = 0
			}
			add(1, 1+rng.Int64N(math.MaxInt32), words...)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RAND_INT_RANGE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
