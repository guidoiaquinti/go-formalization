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
	Input    string
	Existing bool
	Expected string
}

func run() error {
	inputs := []struct{ text, fromNil, fromExisting string }{
		{"null", "null|nil|nil|ok", "true|nil|nil|ok"},
		{"nul", "null|nil|nil|unexpected-eof", "true|true|same|unexpected-eof"},
		{"true", "null|true|new|ok", "true|true|same|ok"},
		{"false", "null|false|new|ok", "true|false|same|ok"},
		{`"wrong"`, "null|false|new|type", "true|true|same|type"},
	}
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range inputs {
		for state, expected := range []string{input.fromNil, input.fromExisting} {
			rows = append(rows, fixture{input.text, state == 1, expected})
			fmt.Fprintln(&wire, index, state)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-pointer-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-pointer-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_POINTER_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakePointerArshaler", "difftest/encoding/json/v2/make-pointer-arshaler/testdata/pointer_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
