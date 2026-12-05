package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanStringNonStringControl",
		"difftest/reflect/string-non-string/testdata/export_test.go",
		"difftest/reflect/string-non-string/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
