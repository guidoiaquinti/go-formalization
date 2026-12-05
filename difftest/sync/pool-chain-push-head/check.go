package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-chain-push-head/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolChainPushHead",
		dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	var expected []string
	appendCase := func(size, accepted int, want string) {
		fmt.Fprintln(&input, size, accepted)
		expected = append(expected, want)
	}
	appendCase(0, 0, "init 8")
	for _, size := range []int{8, 16, 32, 64} {
		appendCase(size, 1, fmt.Sprintf("reuse %d", size))
	}
	for _, size := range []int{8, 16, 32, 1 << 29, 1 << 30} {
		appendCase(size, 0, fmt.Sprintf("grow %d", min(int64(size)*2, 1<<30)))
	}
	for i, got := range check.LeanRows("godiff-sync-pool-chain-push-head", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("130 Go chain pushes and %d Lean routes matched their specifications\n", len(expected))
}
