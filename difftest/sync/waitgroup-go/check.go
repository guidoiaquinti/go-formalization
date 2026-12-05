package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/waitgroup-go/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanWaitGroupGo", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0 0 0\n")
	expected := []string{"panic"}
	for mode := range 2 {
		for initial := 0; initial <= 64; initial++ {
			fmt.Fprintln(&input, 1, initial, mode)
			expected = append(expected, fmt.Sprintf("%d %d", initial+1, initial))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-waitgroup-go", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean WaitGroup.Go profiles matched\n", len(expected))
}
