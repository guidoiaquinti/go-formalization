package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/mutex-lock/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalMutexLock", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0\n1 0\n1 2\n1 1\n")
	expected := []string{"panic", "acquired 1", "slow 2", "slow 1"}
	for i, got := range check.LeanRows("godiff-internal-sync-mutex-lock", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean internal Mutex.Lock profiles matched\n", len(expected))
}
