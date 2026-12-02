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
		{"", "nil-slice|eof", ""},
		{"[]", "[]|ok", ""},
		{"[true,null]", "[true,nil]|ok", ""},
		{"[1e400,false,-1e400]", "[+Inf]|range:/0", "[+Inf,false,-Inf]|range:/0"},
		{"[1e400,!]", "[+Inf]|range:/0", "[+Inf,nil]|syntax"},
		{"[true", "[true,nil]|unexpected-eof", ""},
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
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-array-any", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-array-any-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_ARRAY_ANY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalArrayAny", "difftest/encoding/json/v2/unmarshal-array-any/testdata/any_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
