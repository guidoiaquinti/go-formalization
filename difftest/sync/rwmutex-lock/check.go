package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/rwmutex-lock/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanRWMutexLock", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0 0 0\n")
	expected := []string{"panic"}
	for active := 0; active <= 64; active++ {
		for early := 0; early <= active; early++ {
			fmt.Fprintln(&input, 1, active, early)
			expected = append(expected, fmt.Sprintf("%d %d %t", active-(1<<30), active-early, active != early))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-rwmutex-lock", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean Lock profiles matched\n", len(expected))
}
