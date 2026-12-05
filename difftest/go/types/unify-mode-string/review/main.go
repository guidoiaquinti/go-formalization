package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/types/unify-mode-string/review/testdata/unify_mode_review_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanUnifyModeReview", fixture); err != nil {
		log.Fatal(err)
	}
}
