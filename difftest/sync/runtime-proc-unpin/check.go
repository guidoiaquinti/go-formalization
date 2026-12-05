package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/runtime-proc-unpin/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanRuntimeProcUnpin", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	for depth := 1; depth <= 8; depth++ {
		fmt.Fprintf(&input, "%d %d\n%d %d\n", depth, depth-1, depth, depth)
		expected = append(expected, "still pinned", "can yield")
	}
	for i, got := range check.LeanRows("godiff-sync-runtime-proc-unpin", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean unpin profiles matched\n", len(expected))
}
