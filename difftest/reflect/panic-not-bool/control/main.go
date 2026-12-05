package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanPanicNotBoolControl",
		"difftest/reflect/panic-not-bool/testdata/export_test.go",
		"difftest/reflect/panic-not-bool/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
