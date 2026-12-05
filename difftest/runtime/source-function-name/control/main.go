package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanSourceNameControl",
		"difftest/runtime/source-function-name/control/testdata/control_capture_test.go",
		"difftest/runtime/source-function-name/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
