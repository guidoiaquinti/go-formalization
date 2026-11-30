package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/go/constant/to-float/testdata/control_test.go"
	if err := check.TestInPackage("go/constant", "TestGoLeanToFloatControl", fixture); err != nil {
		log.Fatal(err)
	}
}
