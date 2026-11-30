package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/index/suffixarray/read-slice/testdata/control_test.go"
	if err := check.TestInPackage("index/suffixarray", "TestGoLeanReadSliceControl", fixture); err != nil {
		log.Fatal(err)
	}
}
