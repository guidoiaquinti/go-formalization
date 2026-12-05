package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/checker-has-var-size/review/testdata/cache_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanHasVarSizeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
