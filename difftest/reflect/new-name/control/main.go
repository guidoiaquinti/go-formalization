package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanNewNameControl",
		"difftest/reflect/new-name/testdata/bridge_test.go",
		"difftest/reflect/new-name/control/testdata/new_name_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
