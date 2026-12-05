package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanUpdateExprValueReview",
		"difftest/go/types/checker-update-expr-value/review/testdata/update_expr_value_review_test.go"); err != nil {
		log.Fatal(err)
	}
}
