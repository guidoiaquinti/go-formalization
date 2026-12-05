package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("runtime", "TestGoLeanModuleTextAddrControl",
		"difftest/runtime/module-text-addr/testdata/capture_test.go",
		"difftest/runtime/module-text-addr/control/testdata/module_text_addr_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
