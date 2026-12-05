package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanPrintFunctionNameControl",
		"difftest/runtime/print-function-name/testdata/capture_test.go",
		"difftest/runtime/print-function-name/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
