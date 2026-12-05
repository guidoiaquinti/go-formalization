package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanFunctionInfoEntryControl",
		"difftest/runtime/function-info-entry/testdata/capture_test.go",
		"difftest/runtime/function-info-entry/control/testdata/function_info_entry_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
