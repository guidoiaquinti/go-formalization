package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/net/url/resolve-reference/testdata/control_test.go"
	if err := check.TestInPackage("net/url", "TestGoLeanReferenceReview", fixture); err != nil {
		log.Fatal(err)
	}
}
