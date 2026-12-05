package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	for pending := range 17 {
		fmt.Fprintln(&wire, 0, pending)
		expected = append(expected, fmt.Sprintf("%d panic | %d panic", pending, pending))
		fmt.Fprintln(&wire, 1, pending)
		expected = append(expected, fmt.Sprintf("%d returned | 0 returned", max(0, pending-1)))
	}
	const dir = "difftest/sync/cond-signal/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanCondSignal",
		dir+"export_test.go", dir+"signal_test.go"); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-sync-cond-signal", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d Go and Lean profiles matched per Cond notification method\n", len(expected))
}
