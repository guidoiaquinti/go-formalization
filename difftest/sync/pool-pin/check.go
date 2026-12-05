package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/pool-pin/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanPoolPin",
		dir+"export_test.go", dir+"pin_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("0 0 0\n1 0 1\n1 0 0\n")
	expected := []string{"nil Pool", "cached 0", "slow"}
	for i, got := range check.LeanRows("godiff-sync-pool-pin", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("3 Pool.pin profiles matched the Go and Lean specifications")
}
