package rand

import (
	"math"
)

// The widened multiplication oracle is independent of the pinned
// quotient/remainder implementation of the Park–Miller transition.
func referenceSource(seed int64, warmup int, correctZero, cooked bool) rngSource {
	const modulus = int64(2147483647)
	state := ((seed % modulus) + modulus) % modulus
	if state == 0 && correctZero {
		state = 89482311
	}
	step := func() int64 {
		state = state * 48271 % modulus
		return state
	}
	for range warmup {
		step()
	}
	out := rngSource{feed: 334}
	for i := range out.vec {
		out.vec[i] = step()<<40 ^ step()<<20 ^ step()
		if cooked {
			out.vec[i] ^= rngCooked[i]
		}
	}
	return out
}

func GoLeanNewSourceReview(fatalf, logf func(string, ...any)) {
	const modulus = int64(2147483647)
	seeds := []int64{0, 1, -1, modulus, -modulus, -4 * modulus, math.MinInt64, math.MaxInt64}
	early, zero, uncooked := 0, 0, 0
	for _, seed := range seeds {
		got, ok := NewSource(seed).(*rngSource)
		if !ok {
			fatalf("NewSource(%d) returned %T, want *rngSource", seed, got)
		}
		want := referenceSource(seed, 20, true, true)
		if *got != want {
			fatalf("NewSource(%d) disagreed with full-state widened recurrence", seed)
		}
		other := NewSource(seed).(*rngSource)
		got.Uint64()
		if got == other || *other != want {
			fatalf("NewSource(%d) did not return independent state", seed)
		}
		if referenceSource(seed, 19, true, true) != want {
			early++
		}
		if referenceSource(seed, 20, false, true) != want {
			zero++
		}
		if referenceSource(seed, 20, true, false) != want {
			uncooked++
		}
	}
	if early != 8 || zero != 4 || uncooked != 8 {
		fatalf("warmup, zero and cooked mutants differed %d, %d, %d times", early, zero, uncooked)
	}
	logf("8 complete-state fixtures passed; warmup, zero fallback and cooked mutants differed %d, %d, %d times", early, zero, uncooked)
}
