package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
)

const exhausted = "bounded control exhausted"

type script struct {
	words []int64
	pulls int
}

func (s *script) Seed(int64) { panic("unexpected Seed") }

func (s *script) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(exhausted)
	}
	return s.words[index]
}

type outcome struct {
	value int64
	pulls int
	panic any
}

func perform(f func(*rand.Rand) int64, source *script) (out outcome) {
	defer func() {
		out.panic = recover()
		out.pulls = source.pulls
	}()
	out.value = f(rand.New(source))
	return out
}

func main() {
	for _, width := range []int{31, 63} {
		top := int64(math.MaxInt64)
		invalid := "invalid argument to Int63n"
		if width == 31 {
			top = math.MaxInt32
			invalid = "invalid argument to Int31n"
		}
		cases := []struct {
			name  string
			bound int64
			words []int64
			want  outcome
		}{
			{"invalid", -1, []int64{0}, outcome{panic: invalid}},
			{"power of two", 8, []int64{top}, outcome{value: 7, pulls: 1}},
			{"inclusive cutoff", 3, []int64{top - 2}, outcome{value: 2, pulls: 1}},
			{"repeated rejection", 3, []int64{top - 1, top, 4}, outcome{value: 1, pulls: 3}},
			{"exhaustion", 3, []int64{top}, outcome{pulls: 2, panic: exhausted}},
		}
		for _, test := range cases {
			s := new(script)
			for _, word := range test.words {
				if width == 31 {
					word <<= 32
				}
				s.words = append(s.words, word)
			}
			got := perform(func(r *rand.Rand) int64 {
				if width == 31 {
					return int64(r.Int31n(int32(test.bound)))
				}
				return r.Int63n(test.bound)
			}, s)
			if got != test.want {
				log.Fatalf("width %d %s: got %+v, want %+v", width, test.name, got, test.want)
			}
		}
	}
	fmt.Println("Ten bounded Rand controls passed")
}
