package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/encoding/json/v2/option-flags/review/"
	if err := check.TestInPackage("encoding/json/v2", "TestGoLeanOptionFlagsIndependent", dir+"testdata/flags_test.go"); err != nil {
		log.Fatal(err)
	}
	want := [2]string{
		"262144|524288|1048576|2097152|4194304|8388608|16777216|6596008085030|0",
		"262145|524289|1048577|2097153|4194305|8388609|16777217|6596008085030|0",
	}
	mutants := [2]string{
		"0|524289|2097152|1048576|4194305|8388609|16777217|6596008085028|6596008085030",
		"262144|1048577|1048576|4194305|2097153|16777217|8388609|0|1",
	}
	rows := check.LeanRows("godiff-jsonv2-option-flags", len(want), strings.NewReader("0\n1\n"))
	for i, row := range rows {
		fields, expected, alternatives := strings.Split(row, "|"), strings.Split(want[i], "|"), strings.Split(mutants[i], "|")
		if len(fields) != len(expected) {
			log.Fatalf("option row %d has %d fields, want %d", i, len(fields), len(expected))
		}
		for j, field := range fields {
			if field != expected[j] || field == alternatives[j] {
				log.Fatalf("option row %d field %d: got %q, want %q, mutant %q", i, j, field, expected[j], alternatives[j])
			}
		}
	}
	log.Print("checked 18 Lean fields and rejected 18 alternate flag fields")
}
