package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/net/url/path-fragment/alias-review/testdata/alias_test.go"
	if err := check.TestInPackage("net/url", "TestGoLeanBadSetPathReview", fixture); err != nil {
		log.Fatal(err)
	}
}
