package main

import (
	"bytes"
	"fmt"
	"log"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const profiles = 1 << 16
	var wire bytes.Buffer
	for mask := range profiles {
		fmt.Fprintln(&wire, mask)
	}
	const dir = "difftest/internal/sync/indirect-empty/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanIndirectEmpty",
		dir+"export_test.go", dir+"empty_test.go"); err != nil {
		log.Fatal(err)
	}
	for mask, got := range check.LeanRows("godiff-internal-sync-indirect-empty", profiles, &wire) {
		if want := strconv.FormatBool(mask == 0); got != want {
			log.Fatalf("mask %#04x: Lean %q, want %q", mask, got, want)
		}
	}
	fmt.Printf("%d Go and Lean indirect.empty masks matched\n", profiles)
}
