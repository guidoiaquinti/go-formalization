package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/sync/cond-wait/testdata/"
	if err := check.TestInPackage("sync", "TestGoLeanCondWait",
		dir+"export_test.go", dir+"wait_test.go"); err != nil {
		log.Fatal(err)
	}
	expected := []string{
		"check register unlock wait relock true",
		"check register unlock false",
		"check register unlock wait relock false",
		"check false",
	}
	for i, got := range check.LeanRows("godiff-sync-cond-wait", len(expected), strings.NewReader("0\n1\n2\n3\n")) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Println("4 Go and Lean Cond.Wait profiles matched")
}
