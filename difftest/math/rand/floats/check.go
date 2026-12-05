package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	randv2 "math/rand/v2"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scriptedSource struct {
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
	return int64(s.words[index])
}

// Work with exact fixed-denominator values. big.Float rounds the integer
// to each target precision explicitly, separately from the native conversions.
func contract(words []uint64, narrow bool) (value string, pulls int) {
	for index, word := range words {
		wide := new(big.Float).SetPrec(53).SetUint64(word)
		wide.SetMantExp(wide, -63)
		f, _ := wide.Float64()
		if f == 1 {
			continue
		}
		if narrow {
			single := new(big.Float).SetPrec(24).Set(wide)
			f32, _ := single.Float32()
			if f32 == 1 {
				continue
			}
			return fmt.Sprint(math.Float32bits(f32)), index + 1
		}
		return fmt.Sprint(math.Float64bits(f)), index + 1
	}
	return "panic", len(words) + 1
}

func observed(words []uint64, narrow bool) (value string, pulls int) {
	source := &scriptedSource{words: words}
	defer func() {
		if raised := recover(); raised != nil {
			if raised != source {
				panic(raised)
			}
			value = "panic"
		}
		pulls = source.pulls
	}()
	r := rand.New(source)
	if narrow {
		return fmt.Sprint(math.Float32bits(r.Float32())), source.pulls
	}
	return fmt.Sprint(math.Float64bits(r.Float64())), source.pulls
}

func main() {
	var input strings.Builder
	var expected []string
	add := func(words ...uint64) {
		want64, pulls64 := contract(words, false)
		want32, pulls32 := contract(words, true)
		if got, pulls := observed(words, false); got != want64 || pulls != pulls64 {
			log.Fatalf("Float64 script %v = (%s, %d), want (%s, %d)", words, got, pulls, want64, pulls64)
		}
		if got, pulls := observed(words, true); got != want32 || pulls != pulls32 {
			log.Fatalf("Float32 script %v = (%s, %d), want (%s, %d)", words, got, pulls, want32, pulls32)
		}
		input.WriteByte('0')
		for _, word := range words {
			fmt.Fprintf(&input, " %d", word)
		}
		input.WriteByte('\n')
		expected = append(expected, fmt.Sprintf("%s %d|%s %d", want64, pulls64, want32, pulls32))
	}

	const max = uint64(math.MaxInt64)
	const wideTie = uint64(1<<63 - 1<<9)
	const narrowTie = uint64(1<<63 - 1<<38)
	for _, words := range [][]uint64{
		nil, {0}, {1}, {1 << 62}, {max}, {wideTie - 1}, {wideTie}, {wideTie + 1},
		{narrowTie - (1 << 10)}, {narrowTie - 513}, {narrowTie - 512},
		{narrowTie - 1}, {narrowTie}, {narrowTie + 1},
		{max, narrowTie, 1}, {narrowTie, max, 1 << 62}, {max, max}, {narrowTie, narrowTie},
		{1<<53 + 1}, {1<<53 + 3}, {1<<24 + 1}, {1<<24 + 3},
	} {
		add(words...)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := randv2.New(randv2.NewPCG(seed, 0))
		for i := range 17_000 {
			words := []uint64{rng.Uint64() >> 1, rng.Uint64() >> 1, rng.Uint64() >> 1}
			switch i % 4 {
			case 1:
				words[0] = max - rng.Uint64N(1024)
			case 2:
				words[0] = narrowTie - 1024 + rng.Uint64N(2048)
			case 3:
				words[0] = max
				words[1] = narrowTie
			}
			add(words...)
		}
	}
	for i, got := range check.LeanRows("godiff-rand-floats", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("script %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Rand.Float64 and Rand.Float32 agreed on %d scripts each\n", len(expected))
}
