package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanValueMethodNameControl",
		"difftest/reflect/value-method-name/testdata/export_test.go",
		"difftest/reflect/value-method-name/control/testdata/control_export_test.go",
		"difftest/reflect/value-method-name/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
