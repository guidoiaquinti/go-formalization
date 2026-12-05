package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeFieldByNameFuncControl",
		"difftest/reflect/type-field-by-name-func/testdata/bridge_rtype_test.go",
		"difftest/reflect/type-field-by-name-func/control/testdata/type_field_by_name_func_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
