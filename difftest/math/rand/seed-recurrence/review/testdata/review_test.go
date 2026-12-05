package rand_test

import (
	"math/rand"
	"testing"
)

func TestGoLeanSeedRecurrenceReview(t *testing.T) {
	if failure := rand.GoLeanSeedRecurrenceReview(); failure != "" {
		t.Fatal(failure)
	}
}
