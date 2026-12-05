package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/mutex-lock-slow/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalMutexLockSlow", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0\n2\n8\n10\n1\n4\n")
	expected := []string{"1 false -", "3 false -", "9 false -", "11 false -", "9 true -", "12 true 1"}
	for i, got := range check.LeanRows("godiff-internal-sync-mutex-lock-slow", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean lockSlow profiles matched\n", len(expected))
}
