package main

import (
	"bytes"
	"fmt"
	"log"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const nan = -99

type entry struct{ key, value int }

type leftFloats map[float64]float64
type rightFloats map[float64]float64
type leftValues map[float64]int
type rightValues map[float64][]int

func float(n int) float64 {
	if n == nan {
		return math.NaN()
	}
	return float64(n)
}

func build[M ~map[float64]V, V any](entries []entry, convert func(int) V) M {
	if entries == nil {
		return nil
	}
	result := make(M, len(entries))
	for _, e := range entries {
		result[float(e.key)] = convert(e.value)
	}
	return result
}

// The input entry slices provide an independent lookup of the encoded
// keys. The NaN encoding has no match, even in a map containing that encoding.
func expected(mode int, left, right []entry) string {
	if len(left) != len(right) {
		return "false"
	}
	for _, e := range left {
		i := slices.IndexFunc(right, func(other entry) bool {
			return e.key != nan && e.key == other.key
		})
		if i == -1 {
			return "false"
		}
		switch mode {
		case 0:
			if e.value == nan || e.value != right[i].value {
				return "false"
			}
		case 1:
			if e.value > right[i].value {
				return "false"
			}
		case 2:
			return "panic"
		case 3:
			return "false"
		}
	}
	return "true"
}

func actual(mode int, left, right []entry) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	if mode == 0 {
		return strconv.FormatBool(maps.Equal(build[leftFloats](left, float), build[rightFloats](right, float)))
	}
	a := build[leftValues](left, func(value int) int { return value })
	b := build[rightValues](right, func(value int) []int { return []int{value} })
	var compare func(int, []int) bool
	calls := 0
	switch mode {
	case 1:
		compare = func(value int, other []int) bool { return value <= other[0] }
	case 3:
		compare = func(int, []int) bool {
			calls++
			return false
		}
	}
	got := maps.EqualFunc(a, b, compare)
	if mode == 3 && calls != 1 {
		return fmt.Sprintf("%d comparison calls", calls)
	}
	return strconv.FormatBool(got)
}

func sample(random *rand.Rand) []entry {
	values := make([]entry, 0, 9)
	for key := range 8 {
		if random.IntN(2) == 0 {
			values = append(values, entry{key, random.IntN(8)})
		}
	}
	if random.IntN(11) == 0 {
		values = append(values, entry{nan, random.IntN(8)})
	}
	if len(values) > 0 && random.IntN(7) == 0 {
		values[random.IntN(len(values))].value = nan
	}
	return values
}

func run() error {
	var input bytes.Buffer
	var outcomes []string
	add := func(mode int, left, right []entry) error {
		want := expected(mode, left, right)
		if got := actual(mode, left, right); got != want {
			return fmt.Errorf("mode %d on %v and %v: Go gave %s, want %s", mode, left, right, got, want)
		}
		fmt.Fprintf(&input, "%d %d", mode, len(left))
		for _, entries := range [][]entry{left, right} {
			for _, e := range entries {
				fmt.Fprintf(&input, " %d %d", e.key, e.value)
			}
		}
		input.WriteByte('\n')
		outcomes = append(outcomes, want)
		return nil
	}
	boundaries := [][]entry{
		nil, {}, {{0, 0}}, {{0, 1}}, {{1, 0}}, {{0, nan}}, {{nan, 0}}, {{0, 0}, {1, 1}},
	}
	for _, left := range boundaries {
		for _, right := range boundaries {
			for mode := range 2 {
				if err := add(mode, left, right); err != nil {
					return err
				}
			}
		}
	}
	for _, c := range []struct{ left, right []entry }{
		{nil, []entry{}}, {[]entry{{0, 1}}, nil},
		{[]entry{{1, 1}}, []entry{{0, 1}}}, {[]entry{{0, 1}}, []entry{{0, 1}}},
	} {
		if err := add(2, c.left, c.right); err != nil {
			return err
		}
	}
	if err := add(3, boundaries[len(boundaries)-1], boundaries[len(boundaries)-1]); err != nil {
		return err
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 20_000 {
			left, right := sample(random), sample(random)
			switch j % 4 {
			case 0:
				right = slices.Clone(left)
			case 1:
				right = slices.Clone(left)
				for i := range right {
					right[i].value += random.IntN(3) - 1
				}
			}
			random.Shuffle(len(right), func(i, j int) { right[i], right[j] = right[j], right[i] })
			for mode := range 2 {
				if err := add(mode, left, right); err != nil {
					return err
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-maps-equality", len(outcomes), &input) {
		if got != outcomes[i] {
			return fmt.Errorf("row %d: Lean gave %s, want %s", i, got, outcomes[i])
		}
	}
	fmt.Println("maps.Equal: 60064 cases; maps.EqualFunc: 60069 cases, including four nil callbacks and one early rejection; PCG seeds (17,0), (103,0), (2027,0)")
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
