package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/internal/imageutil/drawycbcr/review/testdata/review_test.go"
	if err := check.TestInPackage("image/internal/imageutil", "TestGoLeanDrawYCbCrReview", fixture); err != nil {
		log.Fatal(err)
	}
}
