package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/net/url/join-path/testdata/control_test.go"
	if err := check.TestInPackage("net/url", "TestGoLeanJoinPathReview", fixture); err != nil {
		log.Fatal(err)
	}
}
