package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanStructFieldByNameFuncControl",
		"difftest/reflect/struct-field-by-name-func/testdata/bridge_func_test.go",
		"difftest/reflect/struct-field-by-name-func/control/testdata/struct_field_by_name_func_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
