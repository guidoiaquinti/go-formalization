package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-space/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintSpace", dir+"print_space_test.go", dir+"capture_test.go"); err != nil {
		log.Fatal(err)
	}
	const inputs = "1\n1 112 114 101 102 105 120\n17 255 0 13 10\n0 102 117 108 108\n"
	wants := []string{"32", "112 114 101 102 105 120 32", "255 0 13 10 32", "102 117 108 108"}
	for i, got := range check.LeanRows("godiff-runtime-print-space", len(wants), strings.NewReader(inputs)) {
		if got != wants[i] {
			log.Fatalf("input %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean agree on four space buffer profiles.")
}
