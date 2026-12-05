package main

import (
	"cmp"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var input strings.Builder
	var expected []string
	add := func(ids []int, want int) {
		for _, id := range ids {
			fmt.Fprintf(&input, "%d ", id)
		}
		fmt.Fprintln(&input)
		expected = append(expected, strconv.Itoa(want))
	}
	sample := func(ids []int) {
		words := make([]string, len(ids))
		want := 0
		for i, id := range ids {
			if id != 0 {
				// Decimal encoding is injective, including any repeated nonzero token.
				words[i] = strconv.Itoa(id)
				if want == 0 {
					want = id
				}
			}
		}
		gotWord := ""
		if want != 0 {
			gotWord = strconv.Itoa(want)
		}
		if cmp.Or(ids...) != want || cmp.Or(words...) != gotWord {
			log.Fatalf("wrong selection on %v", ids)
		}
		add(ids, want)
	}
	sample(nil)
	sample([]int{})
	for bits := range 256 {
		row := make([]int, 8)
		for i := range row {
			if bits&(1<<i) != 0 {
				row[i] = i + 1
			}
		}
		sample(row)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 17000 {
			row := make([]int, rng.IntN(33))
			for i := range row {
				if rng.IntN(3) == 0 {
					row[i] = 1 + rng.IntN(1000)
				}
			}
			sample(row)
		}
	}
	// Signed zero is skipped. NaN is selected even though it is unequal to itself.
	nan := math.Float64frombits(0x7ff8000000000017)
	if got := cmp.Or(math.Copysign(0, -1), nan, 8.0); math.Float64bits(got) != math.Float64bits(nan) {
		log.Fatal("signed zero or NaN selected incorrectly")
	}
	add([]int{0, 1, 2}, 1)
	// A nonnil interface with a dynamically uncomparable value still differs from nil.
	var p *int
	if got := cmp.Or[any](nil, p, 42); got != p {
		log.Fatal("typed nil was not selected")
	}
	add([]int{0, 1, 2}, 1)
	if got, ok := cmp.Or[any](nil, []int(nil), 42).([]int); !ok || got != nil {
		log.Fatal("typed nil slice was not selected")
	}
	add([]int{0, 1, 2}, 1)
	for i, got := range check.LeanRows("godiff-cmp-or", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean=%q want=%q", i, got, expected[i])
		}
	}
	fmt.Printf("cmp.Or: %d profiles agreed\n", len(expected))
}
