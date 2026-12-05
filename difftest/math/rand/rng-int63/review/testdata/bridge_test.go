package rand

func GoLeanReviewSourceInt63() (baseline, maskedStore, unmaskedReturn, nilPanics bool) {
	type step func(*rngSource) int64
	invoke := func(r *rngSource, apply step) (value int64, panicked bool) {
		defer func() { panicked = recover() != nil }()
		return apply(r), false
	}
	check := func(apply step) bool {
		r := rngSource{tap: 1, feed: 0}
		for i := range r.vec {
			r.vec[i] = int64(100 + i)
		}
		const top = -1 << 63
		r.vec[0], r.vec[606], r.vec[605] = -top-1, 2, 5
		first := r
		first.tap, first.feed, first.vec[606] = 0, 606, top+1
		value, panicked := invoke(&r, apply)
		if panicked || value != 1 || r != first {
			return false
		}
		second := first
		second.tap, second.feed, second.vec[605] = 606, 605, top+6
		value, panicked = invoke(&r, apply)
		return !panicked && value == 6 && r == second
	}
	storeMasked := func(r *rngSource) int64 {
		word := r.Int63()
		r.vec[r.feed] = word
		return word
	}
	withoutMask := func(r *rngSource) int64 { return int64(r.Uint64()) }
	_, nilPanics = invoke(nil, (*rngSource).Int63)
	return check((*rngSource).Int63), check(storeMasked), check(withoutMask), nilPanics
}
