package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/go/types/new-context/testdata/"
	if err := check.TestInPackage("go/types", "TestGoLeanNewContext", dir+"context_test.go"); err != nil {
		log.Fatal(err)
	}
	const empty = "true true 0 0 true 0"
	expected := []string{empty + " | " + empty, "true true 1 7 true 1 | " + empty}
	for i, got := range check.LeanRows("godiff-go-types-new-context", len(expected), strings.NewReader("0\n1\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("2 NewContext profiles agreed in Go and Lean")
}
