package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	want := []string{"panic", "0", "1"}
	for i, got := range check.LeanRows("godiff-jsontext-export-encoder", len(want), nil) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanExportEncoder", "difftest/encoding/json/jsontext/export-encoder/testdata/export_test.go"); err != nil {
		log.Fatal(err)
	}
}
