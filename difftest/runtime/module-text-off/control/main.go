package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanModuleTextOffControl",
		"difftest/runtime/module-text-off/testdata/capture_test.go",
		"difftest/runtime/module-text-off/control/testdata/module_text_off_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
