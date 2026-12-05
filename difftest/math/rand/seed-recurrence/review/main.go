package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/math/rand/seed-recurrence/review/testdata/review_test.go"
	const bridge = "difftest/math/rand/seed-recurrence/review/testdata/bridge_test.go"
	if err := check.TestInPackage("math/rand", "TestGoLeanSeedRecurrenceReview", fixture, bridge); err != nil {
		log.Fatal(err)
	}
}
