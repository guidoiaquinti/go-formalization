package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/doc", "TestGoLeanReviewAssumedPackageName",
		"difftest/go/doc/assumed-package-name/review/testdata/assumed_package_name_test.go"); err != nil {
		log.Fatal(err)
	}
}
