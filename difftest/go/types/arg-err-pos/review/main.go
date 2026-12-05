package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/go/types/arg-err-pos/review/testdata/arg_err_pos_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanArgErrPosReview", file); err != nil {
		log.Fatal(err)
	}
}
