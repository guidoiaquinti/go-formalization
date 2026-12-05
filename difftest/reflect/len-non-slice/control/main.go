package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	if err := check.TestInPackage("reflect", "TestGoLeanLenNonSliceControl",
		"difftest/reflect/len-non-slice/testdata/export_test.go",
		"difftest/reflect/len-non-slice/control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
