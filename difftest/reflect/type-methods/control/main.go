package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanRtypeMethodsControl",
		"difftest/reflect/type-methods/testdata/bridge_test.go",
		"difftest/reflect/type-methods/control/testdata/type_methods_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
