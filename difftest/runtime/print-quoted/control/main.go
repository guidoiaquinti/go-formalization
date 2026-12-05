package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-quoted/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintQuotedControl",
		dir+"testdata/capture_test.go", dir+"control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
