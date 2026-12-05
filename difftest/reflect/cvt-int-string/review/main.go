package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const bridge = "difftest/reflect/cvt-int-string/testdata/bridge_test.go"
	const fixture = "difftest/reflect/cvt-int-string/review/testdata/int_string_test.go"
	if err := check.TestInPackage("reflect", "TestGoLeanCvtIntStringReview", bridge, fixture); err != nil {
		log.Fatal(err)
	}
}
