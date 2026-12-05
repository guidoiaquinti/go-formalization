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

type permutationSource struct {
	words []uint64
	pulls int
}

func (s *permutationSource) Seed(int64) { panic("unexpected Seed") }

func (s *permutationSource) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(s)
	}
	return int64(s.words[index])
}

type constructorSource struct{}

func (*constructorSource) Seed(int64)   { panic("constructor called Seed") }
func (*constructorSource) Int63() int64 { panic("constructor called Int63") }

type wideConstructorSource struct{ constructorSource }

func (*wideConstructorSource) Uint64() uint64 { panic("constructor called Uint64") }

func permutationList(values []int) string {
	strs := make([]string, len(values))
	for i, v := range values {
		strs[i] = strconv.Itoa(v)
	}
	return strings.Join(strs, ",")
}

func swapList(values [][2]int) string {
	strs := make([]string, len(values))
	for i, v := range values {
		strs[i] = fmt.Sprintf("%d:%d", v[0], v[1])
	}
	return strings.Join(strs, ",")
}

func actualPermutation(mode, n, stop int, words []uint64) (status string, pulls int, output string) {
	source := &permutationSource{words: words}
	callbackPanic := new(int)
	var calls [][2]int
	defer func() {
		pulls = source.pulls
		if mode == 1 {
			output = swapList(calls)
		}
		if panicValue := recover(); panicValue != nil {
			switch {
			case panicValue == source:
				status = "source"
			case panicValue == callbackPanic:
				status = "swap"
			case n < 0:
				status = "invalid"
			default:
				panic(panicValue)
			}
		}
	}()
	r := rand.New(source)
	if mode == 0 {
		values := r.Perm(n)
		if values == nil {
			panic("Perm returned a nil slice")
		}
		return "ok", 0, permutationList(values)
	}
	r.Shuffle(n, func(i, j int) {
		calls = append(calls, [2]int{i, j})
		if len(calls) == stop {
			panic(callbackPanic)
		}
	})
	return "ok", 0, ""
}

func nextChoice(words []uint64, pulls *int, n uint64, scaled bool) (int, bool) {
	for {
		i := *pulls
		*pulls = i + 1
		if i >= len(words) {
			return 0, false
		}
		if scaled {
			const size = uint64(1) << 32
			product := (words[i] >> 31) * n
			if product%size >= size%n {
				return int(product / size), true
			}
		} else {
			width := 63
			if n <= math.MaxInt32 {
				width = 31
			}
			size := uint64(1) << width
			word := words[i] >> (63 - width)
			if word < size/n*n {
				return int(word % n), true
			}
		}
	}
}

func expectedPermutation(mode, n, stop int, words []uint64) (string, int, string) {
	if n < 0 {
		return "invalid", 0, ""
	}
	pulls := 0
	if mode == 0 {
		result := make([]int, n)
		for i := range result {
			result[i] = i
		}
		for i := range result {
			j, ok := nextChoice(words, &pulls, uint64(i)+1, false)
			if !ok {
				return "source", pulls, ""
			}
			result[i], result[j] = result[j], result[i]
		}
		return "ok", pulls, permutationList(result)
	}
	var calls [][2]int
	for i := n - 1; i > 0; i-- {
		j, ok := nextChoice(words, &pulls, uint64(i)+1, i < math.MaxInt32)
		if !ok {
			return "source", pulls, swapList(calls)
		}
		calls = append(calls, [2]int{i, j})
		if len(calls) == stop {
			return "swap", pulls, swapList(calls)
		}
	}
	return "ok", pulls, swapList(calls)
}

func TestGoLeanPermutation(t *testing.T) {
	var rows strings.Builder
	add := func(mode, n, stop int, words ...uint64) {
		t.Helper()
		wantStatus, wantPulls, wantOutput := expectedPermutation(mode, n, stop, words)
		status, pulls, output := actualPermutation(mode, n, stop, words)
		if status != wantStatus || pulls != wantPulls || output != wantOutput {
			t.Fatalf("mode=%d n=%d stop=%d words=%v: got (%s, %d, %s), want (%s, %d, %s)",
				mode, n, stop, words, status, pulls, output, wantStatus, wantPulls, wantOutput)
		}
		fmt.Fprintf(&rows, "%d %d", mode, n)
		if mode == 1 {
			fmt.Fprintf(&rows, " %d", stop)
		}
		for _, word := range words {
			fmt.Fprintf(&rows, " %d", word)
		}
		fmt.Fprintf(&rows, "|%s %d %s;\n", wantStatus, wantPulls, wantOutput)
	}
	const maxWord = math.MaxInt64
	for mode := range 2 {
		add(mode, -1, 0, maxWord)
		add(mode, 0, 1)
		add(mode, 1, 1, maxWord)
		add(mode, 1, 0)
		add(mode, 2, 0, 0, maxWord)
		add(mode, 2, 1, maxWord, maxWord)
		add(mode, 3, 0, maxWord, 0, maxWord, 0)
		add(mode, 3, 2, 0, 0, maxWord, 0)
		add(mode, 4, 0)
		add(mode, 5, 0, maxWord, 0, 0)
		if mode == 1 && strconv.IntSize == 64 {
			wide := int64(math.MaxInt32) + 1
			add(mode, int(wide), 1, 1<<62)
			add(mode, math.MaxInt32, 1, maxWord)
		} else {
			add(mode, 4, 3, maxWord, 0, 0, 0)
			add(mode, 6, 0, maxWord, maxWord, maxWord, 0, 0, 0, 0)
		}
		for _, seed := range []uint64{17, 103, 2027} {
			rng := randv2.New(randv2.NewPCG(seed, uint64(mode)))
			for i := range 17000 {
				n := rng.IntN(10)
				stop := 0
				if mode == 1 && i%4 == 0 {
					stop = 1 + rng.IntN(6)
				}
				words := make([]uint64, rng.IntN(15))
				for j := range words {
					switch rng.IntN(8) {
					case 0:
						words[j] = 0
					case 1:
						words[j] = maxWord
					default:
						words[j] = rng.Uint64() >> 1
					}
				}
				add(mode, n, stop, words...)
			}
		}
	}
	var nilNarrow *constructorSource
	var nilWide *wideConstructorSource
	for token, src := range []rand.Source{nil, new(constructorSource), new(wideConstructorSource), nilNarrow, nilWide} {
		first, second := rand.New(src), rand.New(src)
		if first == second {
			t.Fatal("New returned the same Rand pointer twice")
		}
		for _, created := range []*rand.Rand{first, second} {
			got, wide, value, pos := rand.GoLeanPermutationInspect(created)
			wantWide, _ := src.(rand.Source64)
			if got != src || wide != wantWide || value != 0 || pos != 0 {
				t.Fatalf("New class %d changed source identities or initialized a nonzero read cache", token)
			}
		}
		if token == 2 || token == 4 {
			fmt.Fprintf(&rows, "2 %d 1|%d %d 0 0\n", token, token, token)
		} else {
			fmt.Fprintf(&rows, "2 %d 0|%d - 0 0\n", token, token)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_RAND_PERMUTATION_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
