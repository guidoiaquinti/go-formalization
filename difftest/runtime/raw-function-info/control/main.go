package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanRawFunctionInfoControl",
		"difftest/runtime/raw-function-info/control/testdata/control_capture_test.go",
		"difftest/runtime/raw-function-info/control/testdata/control_external_test.go"); err != nil {
		log.Fatal(err)
	}
}
