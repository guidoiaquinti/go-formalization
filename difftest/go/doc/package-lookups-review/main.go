package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/doc/package-lookups-review/testdata/lookups_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanPackageLookupsReview", fixture); err != nil {
		log.Fatal(err)
	}
}
