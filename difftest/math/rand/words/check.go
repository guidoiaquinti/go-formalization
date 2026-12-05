package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	randv2 "math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type scripted63 struct {
	words [2]uint64
	trace string
	raise int
}

type sourcePanic struct{}

func (s *scripted63) Seed(int64) { panic("unexpected Seed") }

func (s *scripted63) Int63() int64 {
	index := len(s.trace)
	s.trace += "i"
	if s.raise == index+1 {
		panic(sourcePanic{})
	}
	return int64(s.words[index])
}

type scripted64 struct {
	*scripted63
	word uint64
}

func (s scripted64) Uint64() uint64 {
	s.trace += "u"
	if s.raise == 1 {
		panic(sourcePanic{})
	}
	return s.word
}

type profile struct {
	mode, raise int
	a, b, wide  uint64
}

func observe(p profile, method func(*rand.Rand) uint64) (value string, trace string) {
	source := &scripted63{words: [2]uint64{p.a, p.b}, raise: p.raise}
	var r *rand.Rand
	switch p.mode {
	case 0:
	case 1:
		r = rand.New(source)
	case 2:
		r = rand.New(scripted64{source, p.wide})
	case 3:
		r = rand.New(nil)
	default:
		log.Fatalf("unsupported source mode %d", p.mode)
	}
	defer func() {
		if failure := recover(); failure != nil {
			if p.mode == 1 || p.mode == 2 {
				if failure != (sourcePanic{}) {
					log.Fatalf("unexpected callback outcome for %+v: %v", p, failure)
				}
			}
			value = "panic"
		}
		trace = source.trace
	}()
	return strconv.FormatUint(method(r), 10), ""
}

func contract(p profile) []string {
	if p.mode == 0 || p.mode == 3 {
		return []string{"panic:", "panic:", "panic:", "panic:", "panic:"}
	}
	first := []uint64{p.a % (1 << (strconv.IntSize - 1)), p.a / (1 << 32), p.a, p.a / (1 << 31)}
	result := make([]string, 0, 5)
	for _, word := range first {
		if p.raise == 1 {
			result = append(result, "panic:i")
		} else {
			result = append(result, fmt.Sprintf("%d:i", word))
		}
	}
	switch {
	case p.mode == 2 && p.raise == 1:
		return append(result, "panic:u")
	case p.mode == 2:
		return append(result, fmt.Sprintf("%d:u", p.wide))
	case p.raise == 1:
		return append(result, "panic:i")
	case p.raise == 2:
		return append(result, "panic:ii")
	default:
		word := (p.b%(1<<32))*(1<<32) + p.a/(1<<31)
		return append(result, fmt.Sprintf("%d:ii", word))
	}
}

func main() {
	methods := []func(*rand.Rand) uint64{
		func(r *rand.Rand) uint64 { return uint64(r.Int()) },
		func(r *rand.Rand) uint64 { return uint64(r.Int31()) },
		func(r *rand.Rand) uint64 { return uint64(r.Int63()) },
		func(r *rand.Rand) uint64 { return uint64(r.Uint32()) },
		(*rand.Rand).Uint64,
	}
	var input strings.Builder
	var expected []string
	add := func(p profile) {
		want := contract(p)
		for index, method := range methods {
			value, trace := observe(p, method)
			if got := value + ":" + trace; got != want[index] {
				log.Fatalf("profile %+v, method %d: Go = %s, want %s", p, index, got, want[index])
			}
		}
		modelMode := p.mode
		if modelMode == 3 {
			modelMode = 0
		}
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", strconv.IntSize, modelMode, p.raise, p.a, p.b, p.wide)
		expected = append(expected, strings.Join(want, " "))
	}
	for _, p := range []profile{
		{}, {mode: 3}, {mode: 1, raise: 1}, {mode: 1, raise: 2}, {mode: 2, raise: 1},
		{mode: 1}, {mode: 2}, {mode: 1, a: math.MaxInt64, b: math.MaxInt64},
		{mode: 2, a: math.MaxInt64, b: math.MaxInt64, wide: math.MaxUint64},
		{mode: 1, a: 1 << 31, b: 1}, {mode: 1, a: 1 << 32, b: 2},
		{mode: 2, a: 1 << 31, b: 1, wide: 1 << 63}, {mode: 2, a: 1 << 32, b: 2, wide: 7},
	} {
		add(p)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := randv2.New(randv2.NewPCG(seed, 0))
		for range 17_000 {
			p := profile{mode: 1, a: random.Uint64() & math.MaxInt64, b: random.Uint64() & math.MaxInt64, wide: random.Uint64()}
			add(p)
			p.mode = 2
			add(p)
		}
	}
	for i, got := range check.LeanRows("godiff-rand-words", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean = %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("math/rand word methods agreed with the contract on %d native %d-bit profiles each\n", len(expected), strconv.IntSize)
}
