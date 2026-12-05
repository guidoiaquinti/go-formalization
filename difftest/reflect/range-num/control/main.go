package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/reflect/range-num/"
	if err := check.TestInPackage("reflect", "TestGoLeanRangeNumControl",
		dir+"testdata/export_test.go", dir+"control/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
