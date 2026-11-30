package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, X, Y, Z int
	Want          string
}

func main() {
	rows := []fixture{
		{0, 2, 0, 0, "true"},
		{0, 4, 0, 2, "false"},
		{0, 4, 3, 1, "true"},
		{0, 1, 3, 1, "true"},
		{0, 0, 3, 0, "false"},
		{0, 0, 4, 2, "false"},
		{0, 5, 5, 0, "true"},
		{0, 6, 0, 0, "false"},
		{1, 3, 5, 1, "true"},
		{1, 2, 5, 0, "true"},
		{1, 2, 4, 1, "false"},
		{1, 2, 6, 1, "false"},
		{1, 2, 7, 0, "false"},
		{1, 1, 5, 0, "false"},
	}
	f, err := os.CreateTemp("", "golean-generic-state-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row))
		fmt.Fprintln(&input, row.Mode, row.X, row.Y, row.Z)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_GENERIC_STATE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanGenericStateIndependent",
		"difftest/go/types/generic-state/testdata/state_test.go",
		"difftest/go/types/generic-state/review/testdata/signature_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-generic-state", len(rows), &input) {
		expected, err := strconv.ParseBool(rows[i].Want)
		must(err)
		alternative := strconv.FormatBool(!expected)
		if got != rows[i].Want || got == alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, alternative)
		}
	}
	log.Printf("%d independent cases rejected %d altered decisions; generic native signature remained excluded", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
