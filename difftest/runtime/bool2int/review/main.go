package main

import (
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixtures = "difftest/runtime/bool2int/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanBoolToInt",
		fixtures+"export_test.go", fixtures+"bool_to_int_test.go"); err != nil {
		log.Fatal(err)
	}

	rows := check.LeanRows("godiff-runtime-bool-to-int", 2, nil)
	var zeroFailures, invertedFailures int
	for want, row := range rows {
		value, err := strconv.Atoi(row)
		if err != nil || value != want {
			log.Fatalf("bool2int(%t): Lean = %q, want %d", want == 1, row, want)
		}
		if 0 != want {
			zeroFailures++
		}
		if 1-value != want {
			invertedFailures++
		}
	}
	if zeroFailures != 1 || invertedFailures != 2 {
		log.Fatalf("constant-zero mutant failed %d and inverted mutant failed %d, want 1 and 2", zeroFailures, invertedFailures)
	}
	fmt.Println("Both Boolean inputs match pinned Go and Lean. Constant-zero and inverted mutants fail 1 and 2 cases.")
}
