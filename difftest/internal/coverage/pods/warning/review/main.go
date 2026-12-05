package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/internal/coverage/pods/warning/review/testdata/review_test.go"
	if err := check.TestInPackage("internal/coverage/pods", "TestGoLeanPodsWarningReview", fixture); err != nil {
		log.Fatal(err)
	}
}
