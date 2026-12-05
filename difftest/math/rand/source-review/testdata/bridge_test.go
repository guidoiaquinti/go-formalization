package rand

func GoLeanReviewNewSource() (baseline, shiftedSeed, reused bool) {
	check := func(constructor func(int64) *rngSource) bool {
		first, second := constructor(-7), constructor(-7)
		if first == nil || second == nil || first.tap != 0 || first.feed != 334 ||
			uint64(first.vec[0]) != 0x0e2caf1114f42eb7 ||
			uint64(first.vec[333]) != 0xf00af54382bce615 ||
			uint64(first.vec[606]) != 0x9a534c9dc29519f6 ||
			*first != *second {
			return false
		}
		old := *second
		first.vec[333] ^= 1
		return first != second && *second == old
	}
	shared := newSource(-7)
	return check(newSource), check(func(seed int64) *rngSource { return newSource(seed + 1) }),
		check(func(int64) *rngSource { return shared })
}

func GoLeanReviewRNGUint64() (baseline, wrongWrite, noWrap, nilPanics bool) {
	type step func(*rngSource) uint64
	run := func(r *rngSource, apply step) (value uint64, panicked bool) {
		defer func() { panicked = recover() != nil }()
		return apply(r), false
	}
	check := func(apply step) bool {
		r := rngSource{tap: 1, feed: 0}
		for i := range r.vec {
			r.vec[i] = int64(i + 100)
		}
		r.vec[0], r.vec[606], r.vec[605] = -1, 2, 9
		expected := r
		expected.tap, expected.feed, expected.vec[606] = 0, 606, 1
		if got, panic := run(&r, apply); panic || got != 1 || r != expected {
			return false
		}
		expected.tap, expected.feed, expected.vec[605] = 606, 605, 10
		if got, panic := run(&r, apply); panic || got != 10 || r != expected {
			return false
		}
		shared := rngSource{tap: 4, feed: 4, vec: [rngLen]int64{3: -1}}
		got, panic := run(&shared, apply)
		return !panic && got == ^uint64(1) && shared.tap == 3 && shared.feed == 3 && shared.vec[3] == -2
	}
	writeTap := func(r *rngSource) uint64 {
		old := r.vec
		word := r.Uint64()
		r.vec = old
		r.vec[r.tap] = int64(word)
		return word
	}
	omitWrap := func(r *rngSource) uint64 {
		if r.tap == 0 || r.feed == 0 {
			panic("missing wrap")
		}
		return r.Uint64()
	}
	_, nilPanics = run(nil, (*rngSource).Uint64)
	return check((*rngSource).Uint64), check(writeTap), check(omitWrap), nilPanics
}
