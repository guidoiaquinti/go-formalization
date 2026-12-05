package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/runtime-proc-pin/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeProcPin", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for pid := range 2 {
		for depth := range 8 {
			fmt.Fprintln(&input, pid, depth)
			expected = append(expected, fmt.Sprintf("%d %d", pid, depth+1))
		}
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-proc-pin", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("1024 live Go pin sequences and %d Lean state transitions passed\n", len(expected))
}
