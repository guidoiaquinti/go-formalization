package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/net/url/resolve-path/testdata/control_test.go"
	if err := check.TestInPackage("net/url", "TestGoLeanResolvePathReview", fixture); err != nil {
		log.Fatal(err)
	}
}
