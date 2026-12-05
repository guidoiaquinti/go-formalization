package rand_test

import (
	"math/rand"
	"testing"
)

func TestGoLeanSourceInt63Review(t *testing.T) {
	baseline, maskedStore, unmaskedReturn, nilPanics := rand.GoLeanReviewSourceInt63()
	if !baseline || maskedStore || unmaskedReturn || !nilPanics {
		t.Fatalf("Int63 correct=%t maskedStore=%t unmaskedReturn=%t nilPanics=%t",
			baseline, maskedStore, unmaskedReturn, nilPanics)
	}
}
