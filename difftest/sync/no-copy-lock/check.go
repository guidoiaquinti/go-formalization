package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const fixture = "difftest/sync/no-copy-lock/testdata/no_copy_test.go"
	if err := check.TestInPackage("sync", "TestGoLeanNoCopyMethods", "difftest/sync/no-copy-lock/testdata/export_test.go", fixture); err != nil {
		log.Fatal(err)
	}
	for i, got := range check.LeanRows("godiff-sync-no-copy-lock", 2, strings.NewReader("0\n1\n")) {
		if got != "returned returned" {
			log.Fatalf("receiver profile %d: Lean returned %q", i, got)
		}
	}
	fmt.Println("2 Go and Lean receiver profiles matched per noCopy method")
}
