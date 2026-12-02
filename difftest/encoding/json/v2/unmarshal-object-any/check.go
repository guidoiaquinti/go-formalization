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
	Legacy   bool
	Expected string
}

func run() error {
	inputs := []struct{ text, standard, legacy string }{
		{"", "nil-map|eof", ""},
		{"{}", "{}|ok", ""},
		{`{"a":true,"b":null}`, "{a=true,b=nil}|ok", ""},
		{`{"a":null,"a":true}`, "{a=nil}|duplicate", ""},
		{`{"a":null,"\u0061":true}`, "{a=nil}|duplicate", ""},
		{`{"a":1e400,"b":-1e400}`, "{a=+Inf}|range:/a", "{a=+Inf,b=-Inf}|range:/b"},
		{`{"a":1e400,"b":!}`, "{a=+Inf}|range:/a", "{a=+Inf,b=nil}|syntax"},
		{"{", "{}|unexpected-eof", ""},
	}
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range inputs {
		for legacy := range 2 {
			expected := input.standard
			if legacy == 1 && input.legacy != "" {
				expected = input.legacy
			}
			rows = append(rows, fixture{input.text, legacy == 1, expected})
			fmt.Fprintln(&wire, index, legacy)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-object-any", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-object-any-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_OBJECT_ANY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalObjectAny", "difftest/encoding/json/v2/unmarshal-object-any/testdata/any_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
