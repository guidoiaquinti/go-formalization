package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("go/types", "TestGoLeanSubstListControl",
		"difftest/go/types/subst-list/control/testdata/subst_list_control_test.go"); err != nil {
		log.Fatal(err)
	}
}
