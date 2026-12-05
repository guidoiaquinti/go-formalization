package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanFindModuleDataControl",
		"difftest/runtime/find-module-data/testdata/capture_test.go",
		"difftest/runtime/find-module-data/control/testdata/find_module_data_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
