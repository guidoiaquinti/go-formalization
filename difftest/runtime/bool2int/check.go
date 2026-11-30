package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	for want, row := range check.LeanRows("godiff-runtime-bool-to-int", 2, nil) {
		if row != strconv.Itoa(want) {
			log.Fatalf("Boolean input %t: Lean = %q, want %d", want == 1, row, want)
		}
	}

	const fixtures = "difftest/runtime/bool2int/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanBoolToInt",
		fixtures+"export_test.go", fixtures+"bool_to_int_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("runtime.bool2int: Go and Lean agree for both Boolean inputs.")
}
