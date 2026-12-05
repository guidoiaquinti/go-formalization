package rand

func GoLeanSeedRand(input int32) int32 { return seedrand(input) }

func GoLeanReseedSource(seed int64, present bool) (tap, feed int, vector [rngLen]int64, panicked bool) {
	var source *rngSource
	if present {
		source = &rngSource{tap: 1, feed: 2}
		for i := range source.vec {
			source.vec[i] = int64(i) ^ seed
		}
	}
	defer func() { panicked = recover() != nil }()
	source.Seed(seed)
	return source.tap, source.feed, source.vec, false
}
