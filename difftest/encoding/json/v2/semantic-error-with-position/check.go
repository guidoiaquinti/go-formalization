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
	Mode, Cause int
	Expected    string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for mode, position := range []int{6, 7, 7, 13} {
		for cause := range 4 {
			action, typ, offset, pointer, label := "unmarshal", "bool", position, "/1", "unexpected"
			if mode == 0 {
				action = "marshal"
			}
			if cause == 1 {
				label = "wrapped"
			}
			if cause == 3 {
				action, typ, offset, pointer = "preserved", "string", 99, "/x"
			}
			expected := fmt.Sprintf("%s|%s|%d|%s|%s", action, typ, offset, pointer, label)
			rows = append(rows, fixture{mode, cause, expected})
			fmt.Fprintln(&wire, mode, cause)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-semantic-error-with-position", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-semantic-error-with-position-*")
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
	if err := os.Setenv("GOLEAN_SEMANTIC_ERROR_WITH_POSITION", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanSemanticErrorWithPosition", "difftest/encoding/json/v2/semantic-error-with-position/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
