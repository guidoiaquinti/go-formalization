package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanToTypeControl",
		"difftest/reflect/to-type/testdata/bridge_test.go",
		"difftest/reflect/to-type/control/testdata/typed_nil_test.go",
		"difftest/reflect/to-type/control/testdata/to_type_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
