package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/node-queue-less/review/testdata/priority_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanNodeQueuePriorityReview", fixture); err != nil {
		log.Fatal(err)
	}
}
