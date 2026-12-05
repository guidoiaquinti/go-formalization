package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanStructFieldByIndexControl",
		"difftest/reflect/struct-field-by-index/testdata/bridge_test.go",
		"difftest/reflect/struct-field-by-index/control/testdata/struct_field_by_index_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
