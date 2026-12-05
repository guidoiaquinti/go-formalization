package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanStructFieldByNameControl",
		"difftest/reflect/struct-field-by-name/testdata/bridge_test.go",
		"difftest/reflect/struct-field-by-name/control/testdata/struct_field_by_name_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
