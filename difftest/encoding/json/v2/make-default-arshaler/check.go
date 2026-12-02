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
	Index    int
	Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for i, expected := range []string{
		"true", "-7", "-7", "-7", "-7", "-7", "7", "7", "7", "7", "7", "7",
		"1.25", "1.25", "invalid", "invalid", "[5]", "invalid", "invalid", "false",
		`{"key":true}`, "11", "[5]", `"plain"`, `{"Field":true}`, "invalid",
		`"BQ=="`, `"BQ=="`, "[5]", "[5]",
	} {
		rows = append(rows, fixture{i + 1, expected})
		fmt.Fprintln(&wire, i+1)
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-default-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-default-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_DEFAULT_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeDefaultArshaler", "difftest/encoding/json/v2/make-default-arshaler/testdata/default_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
