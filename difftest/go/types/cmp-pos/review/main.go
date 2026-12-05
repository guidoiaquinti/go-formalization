package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/cmp-pos/review/testdata/cmp_pos_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanCmpPosReview", file); err != nil {
		log.Fatal(err)
	}
}
