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
	Kind, NilAsNull int
	Expected        string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for kind, standard := range []string{
		"{}|ok", "{}|ok", `{"a":null}|ok`, `{"A":false,"a":true,"z":null}|ok`, `{"a":true,"b"|type`,
	} {
		for nilAsNull := range 2 {
			expected := standard
			if kind == 0 && nilAsNull == 1 {
				expected = "null|ok"
			}
			rows = append(rows, fixture{kind, nilAsNull, expected})
			fmt.Fprintln(&wire, kind, nilAsNull)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-object-any", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-marshal-object-any-*")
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
	if err := os.Setenv("GOLEAN_MARSHAL_OBJECT_ANY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMarshalObjectAny", "difftest/encoding/json/v2/marshal-object-any/testdata/any_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
