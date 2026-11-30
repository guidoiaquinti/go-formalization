package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	// The zero value uses SHAKE256. The rates are (1600 - capacity) / 8.
	input := "0 0\n32 168\n64 136\n"
	want := []string{"64 136 136 64 136", "32 168 168 32 168", "64 136 136 64 136"}
	for i, got := range check.LeanRows("godiff-shake-metadata", len(want), strings.NewReader(input)) {
		if got != want[i] {
			log.Fatalf("metadata row %d: Lean %q, expected %q", i, got, want[i])
		}
	}
	internal := []string{"0 0", "32 168", "64 136"}
	for i, got := range check.LeanRows("godiff-shake-metadata", len(internal), strings.NewReader(input), "internal") {
		if got != internal[i] {
			log.Fatalf("internal metadata row %d: Lean %q, expected %q", i, got, internal[i])
		}
	}
	if err := check.TestInPackage("crypto/sha3", "TestGoLeanShakeMetadata", "difftest/crypto/sha3/shake-metadata/testdata/metadata_test.go"); err != nil {
		log.Fatal(err)
	}
}
