package rand

import (
	"math"
)

type seedReviewSource struct {
	rand       *Rand
	seenSeed   int64
	seenCursor int8
	calls      int
	fail       bool
}

func (s *seedReviewSource) Int63() int64 { panic("unexpected generation") }

func (s *seedReviewSource) Seed(seed int64) {
	s.calls++
	s.seenSeed = seed
	s.seenCursor = s.rand.readPos
	if s.fail {
		panic("fixture")
	}
}

func seedReviewPanic(fn func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	fn()
	return false
}

func GoLeanRandSeedReview(fatalf, logf func(string, ...any)) {
	const seed = math.MinInt64 + 29
	const oldValue = int64(0x3467723123)
	const oldCursor = int8(5)
	for _, variant := range []struct {
		name      string
		seed      func(*Rand, int64)
		wantFails int
	}{
		{"Go", (*Rand).Seed, 0},
		{"reset before callback", func(r *Rand, seed int64) {
			r.readPos = 0
			r.src.Seed(seed)
		}, 2},
		{"clear the stored read value", func(r *Rand, seed int64) {
			r.Seed(seed)
			r.readVal = 0
		}, 1},
		{"truncate the seed", func(r *Rand, seed int64) {
			r.Seed(int64(int32(seed)))
		}, 2},
	} {
		failures := 0
		for _, fail := range []bool{false, true} {
			r := &Rand{readVal: oldValue, readPos: oldCursor}
			src := &seedReviewSource{rand: r, fail: fail}
			r.src = src
			panicked := seedReviewPanic(func() { variant.seed(r, seed) })
			var wantCursor int8
			if fail {
				wantCursor = oldCursor
			}
			if src.calls != 1 || src.seenSeed != seed || src.seenCursor != oldCursor ||
				panicked != fail || r.readPos != wantCursor || r.readVal != oldValue || r.src != src {
				failures++
			}
		}
		if failures != variant.wantFails {
			fatalf("%s differed on %d fixtures, want %d", variant.name, failures, variant.wantFails)
		}
		logf("%s differed on %d ordinary fixtures", variant.name, failures)
	}
	absent := &Rand{readVal: oldValue, readPos: oldCursor}
	if !seedReviewPanic(func() { (*Rand)(nil).Seed(seed) }) ||
		!seedReviewPanic(func() { absent.Seed(seed) }) ||
		absent.readVal != oldValue || absent.readPos != oldCursor {
		fatalf("nil receiver or missing source did not preserve the panic behavior")
	}
	for _, existing := range []bool{false, true} {
		locked := &lockedSource{}
		var original *rngSource
		if existing {
			original = &rngSource{tap: 7, feed: 3}
			locked.s = original
		}
		r := &Rand{src: locked, s64: locked, readVal: oldValue, readPos: oldCursor}
		r.Seed(seed)
		want := NewSource(seed).(*rngSource)
		if r.readVal != oldValue || r.readPos != 0 || r.src != locked || r.s64 != locked ||
			locked.s == nil || *locked.s != *want || existing && locked.s != original {
			fatalf("unexpected locked seeding outcome with existing=%t", existing)
		}
	}
}
