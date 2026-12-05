package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("compress/lzw", "TestGoLeanLZWStateReview", "difftest/compress/lzw/state-review/testdata/state_test.go"); err != nil {
		log.Fatal(err)
	}
}
