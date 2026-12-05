package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const file = "difftest/reflect/type-align/review/testdata/type_align_review_test.go"
	const metadata = "difftest/reflect/type-field-align/testdata/bridge_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeAlignReview", metadata, file); err != nil {
		log.Fatal(err)
	}
}
