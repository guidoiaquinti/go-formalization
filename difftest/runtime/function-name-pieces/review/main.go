package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/runtime/function-name-pieces/review/testdata/function_name_pieces_review_test.go"
	if err := check.TestInPackage("runtime", "TestGoLeanNamePiecesReview", file); err != nil {
		log.Fatal(err)
	}
}
