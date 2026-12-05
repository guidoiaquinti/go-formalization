package rand

func GoLeanNewSourcePrivateState(seed int64, checkFresh bool) (int, int, [rngLen]int64, bool) {
	const modulus = int64(2147483647)
	state := (seed%modulus + modulus) % modulus
	if state == 0 {
		state = 89482311
	}
	advance := func() int64 {
		state = state * 48271 % modulus
		return state
	}
	for range 20 {
		advance()
	}
	first := newSource(seed)
	if first == nil || first.tap != 0 || first.feed != 334 {
		return 0, 0, [rngLen]int64{}, false
	}
	for i, cooked := range rngCooked {
		want := advance()<<40 ^ advance()<<20 ^ advance() ^ cooked
		if first.vec[i] != want {
			return 0, 0, [rngLen]int64{}, false
		}
	}
	if checkFresh {
		second := newSource(seed)
		if first == second || *first != *second {
			return 0, 0, [rngLen]int64{}, false
		}
		first.vec[0]++
		if first.vec[0] == second.vec[0] {
			return 0, 0, [rngLen]int64{}, false
		}
		first.vec[0]--
	}
	return first.tap, first.feed, first.vec, true
}
