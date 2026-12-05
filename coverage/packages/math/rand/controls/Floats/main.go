package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
)

const (
	tie64 = int64(math.MaxInt64 - 511)
	tie32 = tie64 - (1 << 38)
)

type fixture struct {
	words []int64
	pulls int
}

func (s *fixture) Seed(int64) { panic("unexpected Seed") }

func (s *fixture) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(s)
	}
	return s.words[index]
}

func main() {
	float64Bits := func(r *rand.Rand) uint64 { return math.Float64bits(r.Float64()) }
	float32Bits := func(r *rand.Rand) uint64 { return uint64(math.Float32bits(r.Float32())) }
	for _, f := range []struct {
		name  string
		call  func(*rand.Rand) uint64
		draws []int64
		want  uint64
	}{
		{"Float64 below midpoint", float64Bits, []int64{tie64 - 1}, 0x3fefffffffffffff},
		{"Float64 midpoint retry", float64Bits, []int64{tie64, 1 << 62}, 0x3fe0000000000000},
		{"Float32 below double-round midpoint", float32Bits, []int64{tie32 - 1}, 0x3f7fffff},
		{"Float32 retry after both midpoint classes", float32Bits, []int64{tie64, tie32, 1}, 0x20000000},
	} {
		s := &fixture{words: f.draws}
		if got := f.call(rand.New(s)); got != f.want || s.pulls != len(f.draws) {
			log.Fatalf("%s = %#x after %d pulls, want %#x after %d pulls", f.name, got, s.pulls, f.want, len(f.draws))
		}
	}
	s := &fixture{words: []int64{tie64, tie32}}
	func() {
		defer func() {
			if got := recover(); got != s || s.pulls != 3 {
				log.Fatalf("retry exhaustion panicked with %v after %d pulls", got, s.pulls)
			}
		}()
		rand.New(s).Float32()
	}()
	fmt.Println("Five float rounding and retry controls passed")
}
