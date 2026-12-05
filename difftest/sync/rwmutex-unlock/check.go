package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/rwmutex-unlock/testdata/"
	var input strings.Builder
	expected := []string{"panic", "fatal 1073741824", "fatal 1073741825"}
	input.WriteString("0 0\n1 0\n1 1\n")
	for waiters := int32(0); waiters <= 64; waiters++ {
		fmt.Fprintln(&input, 1, waiters-(1<<30))
		expected = append(expected, fmt.Sprintf("released %d %d", waiters, waiters))
	}
	for i, got := range check.LeanRows("godiff-sync-rwmutex-unlock", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	if err := check.TestInPackage("sync", "TestGoLeanRWMutexUnlock", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%d deterministic Go and Lean Unlock profiles matched\n", len(expected))
}
