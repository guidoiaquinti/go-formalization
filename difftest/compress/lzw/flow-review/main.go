package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("compress/lzw", "TestGoLeanLZWFlowReview", "difftest/compress/lzw/flow-review/testdata/flow_test.go"); err != nil {
		log.Fatal(err)
	}
}
