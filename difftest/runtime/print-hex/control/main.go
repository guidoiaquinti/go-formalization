package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanPrintHexControl",
		"difftest/runtime/print-hex/testdata/capture_test.go",
		"difftest/runtime/print-hex/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
