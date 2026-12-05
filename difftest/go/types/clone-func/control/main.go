package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanCloneFuncControl",
		"difftest/go/types/clone-func/control/testdata/clone_func_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
