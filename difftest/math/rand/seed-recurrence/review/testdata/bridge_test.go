package rand

import "math"

func GoLeanSeedRecurrenceReview() string {
	const modulus int64 = 2147483647
	step := func(value int64) int64 {
		return (value*48271%modulus + modulus) % modulus
	}
	checkStep := func(call func(int32) int32) bool {
		for _, x := range []int32{math.MinInt32, -44488, -1, 0, 44488, math.MaxInt32} {
			if int64(call(x)) != step(int64(x)) {
				return false
			}
		}
		return true
	}
	if !checkStep(seedrand) {
		return "seedrand disagreed with the widened nonnegative modular recurrence"
	}
	if checkStep(func(x int32) int32 { return int32(int64(x) * 48271 % modulus) }) {
		return "control did not reject a negative signed remainder"
	}

	expectedState := func(seed int64) rngSource {
		state := rngSource{feed: 334}
		x := (seed%modulus + modulus) % modulus
		if x == 0 {
			x = 89482311
		}
		for range 20 {
			x = step(x)
		}
		for index, cooked := range rngCooked {
			first := step(x)
			second := step(first)
			x = step(second)
			state.vec[index] = (first << 40) ^ (second << 20) ^ x ^ cooked
		}
		return state
	}
	checkSeed := func(call func(*rngSource, int64)) bool {
		source := rngSource{tap: 8, feed: 9}
		for index := range source.vec {
			source.vec[index] = int64(index)
		}
		for _, seed := range []int64{0, -modulus, math.MinInt64, 1} {
			call(&source, seed)
			if source != expectedState(seed) {
				return false
			}
		}
		return true
	}
	if !checkSeed((*rngSource).Seed) {
		return "Seed failed to replace the cursors or complete vector from the widened recurrence"
	}
	if checkSeed(func(source *rngSource, seed int64) {
		last := source.vec[len(source.vec)-1]
		source.Seed(seed)
		source.vec[len(source.vec)-1] = last
	}) {
		return "control did not reject leaving the final word unchanged"
	}
	return ""
}
