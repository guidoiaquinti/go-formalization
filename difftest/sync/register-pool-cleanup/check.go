package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/register-pool-cleanup/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanRegisterPoolCleanup", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	// Tag 3 represents the installed package cleanup callback.
	input := strings.NewReader("3 1\n1 2\n2 0\n")
	expected := []string{"1", "2", "0"}
	for i, got := range check.LeanRows("godiff-sync-register-pool-cleanup", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 cleanup registration transitions matched in Go and Lean")
}
