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
	Kind, Mode int
	Expected   string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for kind, standard := range []string{"true|false", `"method"|true`, "duration-error|true"} {
		for mode := range 3 {
			expected := standard
			if mode == 1 {
				expected = "sentinel"
			}
			rows = append(rows, fixture{kind, mode, expected + "|cached"})
			fmt.Fprintln(&wire, kind, mode)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-lookup-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-lookup-arshaler-*")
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
	if err := os.Setenv("GOLEAN_LOOKUP_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanLookupArshaler", "difftest/encoding/json/v2/lookup-arshaler/testdata/lookup_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
