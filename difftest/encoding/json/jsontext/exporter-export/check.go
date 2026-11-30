package main

import (
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const denied = "unauthorized call to Export"
	want := []string{"ok", denied, denied}
	for i, got := range check.LeanRows("godiff-jsontext-export-capability", len(want), nil) {
		if got != want[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, want[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanExporterExport",
		"difftest/encoding/json/jsontext/exporter-export/testdata/export_test.go"); err != nil {
		log.Fatal(err)
	}
}
