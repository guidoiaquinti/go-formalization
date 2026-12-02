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
	Raw      bool
	Expected string
}

func run() error {
	inputs := []struct{ text, standard, raw string }{
		{"null", "nil|ok", ""},
		{"false", "bool:false|ok", ""},
		{"true", "bool:true|ok", ""},
		{`"cat"`, "string:cat|ok", ""},
		{`"a\u03b2"`, "string:aβ|ok", ""},
		{"-0", "float:-0|ok", "raw:-0|ok"},
		{"125e-2", "float:1.25|ok", "raw:125e-2|ok"},
		{"1e400", "float:+Inf|range", "raw:1e400|ok"},
		{"{}", "object:0|ok", ""},
		{"[]", "array:0|ok", ""},
		{"", "nil|eof", ""},
		{"!", "nil|syntax", ""},
	}
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range inputs {
		for raw := range 2 {
			expected := input.standard
			if raw == 1 && input.raw != "" {
				expected = input.raw
			}
			rows = append(rows, fixture{input.text, raw == 1, expected})
			fmt.Fprintln(&wire, index, raw)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-value-any", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-value-any-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_VALUE_ANY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalValueAny", "difftest/encoding/json/v2/unmarshal-value-any/testdata/any_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
