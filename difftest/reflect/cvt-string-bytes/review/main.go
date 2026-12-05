package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/reflect/cvt-string-bytes/testdata/bridge_test.go"
	const fixture = "difftest/reflect/cvt-string-bytes/review/testdata/bytes_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanCvtStringBytesReview", bridge, fixture); err != nil {
		log.Fatal(err)
	}
}
