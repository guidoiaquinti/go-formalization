package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanCapNonSliceControl",
		"difftest/reflect/cap-non-slice/testdata/export_test.go",
		"difftest/reflect/cap-non-slice/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
