package rand_test

import (
	"math/rand"
	"testing"
)

func TestGoLeanRandSeedReview(t *testing.T) {
	rand.GoLeanRandSeedReview(t.Fatalf, t.Logf)
}
