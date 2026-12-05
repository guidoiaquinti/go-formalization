package rand_test

import (
	"math"
	"math/rand"
	"slices"
	"strconv"
	"testing"
)

type permutationReviewSource struct {
	words []int64
	pulls int
}

func (s *permutationReviewSource) Seed(int64) { panic("unexpected Seed") }

func (s *permutationReviewSource) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.words) {
		panic(s)
	}
	return s.words[index]
}

type permutationReviewWideSource struct{ permutationReviewSource }

func (*permutationReviewWideSource) Uint64() uint64 { panic("unexpected Uint64") }

func TestGoLeanPermutationReview(t *testing.T) {
	plain := &permutationReviewSource{}
	wide := &permutationReviewWideSource{}
	var typedNil *permutationReviewWideSource
	var typedNilNarrow *permutationReviewSource
	for _, f := range []struct {
		source rand.Source
		wide   rand.Source64
	}{
		{nil, nil},
		{plain, nil},
		{wide, wide},
		{typedNil, typedNil},
		{typedNilNarrow, nil},
	} {
		first, second := rand.New(f.source), rand.New(f.source)
		source, wide, readVal, readPos := rand.GoLeanReviewRandFields(first)
		if first == second || source != f.source || wide != f.wide || readVal != 0 || readPos != 0 {
			t.Fatal("New did not preserve source identity or initialize a fresh empty Rand")
		}
	}
	if plain.pulls != 0 || wide.pulls != 0 {
		t.Fatal("New drew from the source")
	}

	perm := &permutationReviewSource{words: []int64{math.MaxInt64, 0, math.MaxInt64, 1 << 32, 2 << 32}}
	r := rand.New(perm)
	if got := r.Perm(0); got == nil || len(got) != 0 || perm.pulls != 0 {
		t.Fatal("Perm(0) must return a nonnil empty slice and make no draws")
	}
	if got := r.Perm(4); !slices.Equal(got, []int{1, 2, 3, 0}) || perm.pulls != 5 {
		t.Fatalf("Perm(4) = %v after %d pulls; want [1 2 3 0] after 5", got, perm.pulls)
	}

	single := &permutationReviewSource{words: []int64{math.MaxInt64}}
	if got := rand.New(single).Perm(1); !slices.Equal(got, []int{0}) || single.pulls != 1 {
		t.Fatalf("Perm(1) = %v after %d pulls; want [0] after one", got, single.pulls)
	}

	shuffle := &permutationReviewSource{words: []int64{math.MaxInt64, 0, 1 << 62, 0}}
	r = rand.New(shuffle)
	r.Shuffle(1, func(int, int) { t.Fatal("Shuffle(1) invoked swap") })
	if shuffle.pulls != 0 {
		t.Fatal("Shuffle(1) must make no draws")
	}
	var swaps [][2]int
	r.Shuffle(4, func(i, j int) { swaps = append(swaps, [2]int{i, j}) })
	if !slices.Equal(swaps, [][2]int{{3, 3}, {2, 1}, {1, 0}}) || shuffle.pulls != 4 {
		t.Fatalf("Shuffle(4) trace=%v draws=%d", swaps, shuffle.pulls)
	}

	if strconv.IntSize == 64 {
		wideBound := int64(math.MaxInt32) + 1
		original := &permutationReviewSource{words: []int64{2}}
		stop := new(int)
		callbacks := 0
		func() {
			defer func() {
				if got := recover(); got != stop || callbacks != 1 || original.pulls != 1 {
					t.Fatalf("wide Shuffle: panic=%v callbacks=%d draws=%d", got, callbacks, original.pulls)
				}
			}()
			rand.New(original).Shuffle(int(wideBound), func(i, j int) {
				callbacks++
				if int64(i) != wideBound-1 || j != 2 {
					t.Fatalf("wide Shuffle first callback = (%d, %d)", i, j)
				}
				panic(stop)
			})
		}()
	}
}
