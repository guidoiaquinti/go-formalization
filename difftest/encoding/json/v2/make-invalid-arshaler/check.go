package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Type, Legacy    int
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for typ := range 3 {
		for _, test := range []struct {
			input, legacyResult string
			end                 int
		}{
			{" null", "ok", 5}, {" true", "after", 5},
			{" [true]", "after", 7}, {" tX", "syntax", 0},
		} {
			for legacy := range 2 {
				result, offset := "before", 0
				if legacy == 1 {
					result, offset = test.legacyResult, test.end
				}
				expected := fmt.Sprintf("before|%s|%d", result, offset)
				rows = append(rows, fixture{typ, legacy, test.input, expected})
				fmt.Fprint(&wire, legacy)
				for _, b := range []byte(test.input) {
					fmt.Fprint(&wire, " ", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-invalid-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-invalid-arshaler-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_MAKE_INVALID_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeInvalidArshaler", "difftest/encoding/json/v2/make-invalid-arshaler/testdata/invalid_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
