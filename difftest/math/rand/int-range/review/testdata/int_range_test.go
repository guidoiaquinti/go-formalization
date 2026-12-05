package rand_test

import (
	"math/rand"
	"strconv"
	"testing"
)

type rangeReviewSource struct {
	draws []int64
	pulls int
}

func (s *rangeReviewSource) Seed(int64) { panic("unexpected Seed") }

func (s *rangeReviewSource) Int63() int64 {
	index := s.pulls
	s.pulls++
	if index >= len(s.draws) {
		panic(s)
	}
	return s.draws[index]
}

func TestGoLeanIntRangeReview(t *testing.T) {
	const narrowEdge = int64(1<<31 - 1)
	first := (narrowEdge << 32) | 5
	narrow := &rangeReviewSource{draws: []int64{first, 11 << 32}}
	if got := rand.New(narrow).Intn(int(narrowEdge)); got != 11 || narrow.pulls != 2 {
		t.Fatalf("narrow boundary: got %d from %d draws", got, narrow.pulls)
	}
	if strconv.IntSize == 64 {
		wide := &rangeReviewSource{draws: []int64{first}}
		bound := narrowEdge + 1
		if got := rand.New(wide).Intn(int(bound)); got != 5 || wide.pulls != 1 {
			t.Fatalf("wide boundary: got %d from %d draws", got, wide.pulls)
		}
	}
	noDraw := new(rangeReviewSource)
	func() {
		defer func() {
			if got := recover(); got != "invalid argument to Intn" || noDraw.pulls != 0 {
				t.Fatalf("nonpositive bound panic = %v after %d draws", got, noDraw.pulls)
			}
		}()
		rand.New(noDraw).Intn(0)
	}()

	// Three times 0xaaaaaaab is 2*2^32+1, an exact low-word threshold hit.
	threshold := &rangeReviewSource{draws: []int64{0xaaaaaaab << 31}}
	if got := rand.GoLeanReviewInt31n(rand.New(threshold), 3); got != 2 || threshold.pulls != 1 {
		t.Fatalf("threshold tie: got %d from %d draws", got, threshold.pulls)
	}
	reject := &rangeReviewSource{draws: []int64{0, 0xaaaaaaab << 31}}
	if got := rand.GoLeanReviewInt31n(rand.New(reject), 3); got != 2 || reject.pulls != 2 {
		t.Fatalf("strictly below threshold: got %d from %d draws", got, reject.pulls)
	}
	fail := &rangeReviewSource{draws: []int64{0}}
	func() {
		defer func() {
			if got := recover(); got != fail || fail.pulls != 2 {
				t.Fatalf("exhausted script panic = %v after %d draws", got, fail.pulls)
			}
		}()
		rand.GoLeanReviewInt31n(rand.New(fail), 3)
	}()
}
