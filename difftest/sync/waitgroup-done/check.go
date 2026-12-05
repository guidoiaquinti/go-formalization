package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/waitgroup-done/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanWaitGroupDone", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0 0 0\n")
	expected := []string{"panic nil"}
	for _, count := range []uint32{0, 1, 2, 3, 64, math.MaxInt32} {
		for waiters := uint32(0); waiters <= 64; waiters++ {
			fmt.Fprintln(&input, 1, count, waiters)
			switch count {
			case 0:
				expected = append(expected, fmt.Sprintf("panic -1 %d", waiters))
			case 1:
				expected = append(expected, fmt.Sprintf("done 0 0 %d", waiters))
			default:
				expected = append(expected, fmt.Sprintf("done %d %d 0", count-1, waiters))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-sync-waitgroup-done", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d deterministic Go and Lean Done profiles matched\n", len(expected))
}
