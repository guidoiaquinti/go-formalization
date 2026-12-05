package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/image/jpeg/is-rgb/review/testdata/is_rgb_review_test.go"
	if err := check.TestInPackage("image/jpeg", "TestGoLeanJPEGIsRGBReview", fixture); err != nil {
		log.Fatal(err)
	}
}
