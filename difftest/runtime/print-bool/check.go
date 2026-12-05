package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/runtime/print-bool/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanPrintBool", dir+"print_bool_test.go", dir+"capture_test.go"); err != nil {
		log.Fatal(err)
	}
	wants := []string{"false", "true"}
	for i, got := range check.LeanRows("godiff-runtime-print-bool", len(wants), strings.NewReader("0\n1\n")) {
		if got != wants[i] {
			log.Fatalf("input %d: Lean emitted %q, want %q", i, got, wants[i])
		}
	}
	fmt.Println("Go and Lean agree on both Boolean inputs.")
}
