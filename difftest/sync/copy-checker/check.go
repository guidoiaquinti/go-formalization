package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/copy-checker/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanCopyChecker",
		dir+"export_test.go", dir+"checker_test.go"); err != nil {
		log.Fatal(err)
	}
	input := strings.NewReader("-1 0 0 0\n1 0 0 1\n1 1 1 0\n1 2 2 0\n")
	expected := []string{"nil receiver", "returned 1", "returned 1", "sync.Cond is copied"}
	for i, got := range check.LeanRows("godiff-sync-copy-checker", len(expected), input) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("4 Go and Lean copyChecker.check profiles matched")
}
