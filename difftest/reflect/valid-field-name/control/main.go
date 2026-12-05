package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanValidFieldNameControl",
		"difftest/reflect/valid-field-name/testdata/export_test.go",
		"difftest/reflect/valid-field-name/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
