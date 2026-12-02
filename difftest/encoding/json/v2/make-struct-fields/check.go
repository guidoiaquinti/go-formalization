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
	Conflict bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for index, want := range []string{
		"A:1:0.1,X:2:1.0,B:3:1.1,Z:0:2|-",
		"A:1:0.1,C:2:1.1,Z:0:2|-",
		"A:1:0.1,B:2:1.1,X:0:2|-",
		"|-",
		"|1",
		"|-",
		"Z:0:1|0.0",
	} {
		rows = append(rows, fixture{index, want, index == 3 || index == 5})
		fmt.Fprintln(&wire, index)
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-struct-fields", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-struct-fields-*")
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
	if err := os.Setenv("GOLEAN_MAKE_STRUCT_FIELDS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeStructFields", "difftest/encoding/json/v2/make-struct-fields/testdata/fields_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
