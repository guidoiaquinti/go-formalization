package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-pin-slow/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolPinSlow",
		dir+"export_test.go", dir+"pin_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 1 1 1\n0 0 1 0\n0 0 1 1\n")
	expected := []string{"false false 1 0", "true true 1 0", "true false 1 0"}
	for i, got := range check.LeanRows("godiff-sync-pool-pin-slow", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 Pool.pinSlow profiles matched in Go and Lean")
}
