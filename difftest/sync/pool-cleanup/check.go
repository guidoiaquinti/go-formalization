package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-cleanup/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolCleanup", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0 0 0 0\n0 1 0 0 8\n0 0 1 10 0\n0 1 1 9 7\n1 0 1 7 0\n")
	expected := []string{"0 0 false false", "0 0 false false", "0 10 true false", "0 9 true false", "0 7 true false"}
	for i, got := range check.LeanRows("godiff-sync-pool-cleanup", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("4 cleanup profiles and the startup callback matched in Go and Lean")
}
