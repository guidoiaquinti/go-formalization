package rand_test

import (
	"math/rand"
	"testing"
)

func TestGoLeanRandSourceReview(t *testing.T) {
	t.Run("seed_and_identity", func(t *testing.T) {
		baseline, shiftedSeed, reused := rand.GoLeanReviewNewSource()
		if !baseline || shiftedSeed || reused {
			t.Fatalf("newSource baseline=%t shiftedSeed=%t reused=%t", baseline, shiftedSeed, reused)
		}
	})
	t.Run("wrapping_and_vector_update", func(t *testing.T) {
		baseline, wrongWrite, noWrap, nilPanics := rand.GoLeanReviewRNGUint64()
		if !baseline || wrongWrite || noWrap || !nilPanics {
			t.Fatalf("Uint64 baseline=%t wrongWrite=%t noWrap=%t nilPanics=%t",
				baseline, wrongWrite, noWrap, nilPanics)
		}
	})
}
