package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeMethodByNameControl",
		"difftest/reflect/type-method-by-name/testdata/bridge_test.go",
		"difftest/reflect/type-method-by-name/control/testdata/type_method_by_name_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
