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
	Kind, Custom, NilAsNull int
	Expected                string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for kind, standard := range []string{"null", "false", "true", `"a\"b"`, "1.5", "type", "type", "{}", "{}", "[]", "[]", "17", "type"} {
		for custom := range 2 {
			for nilAsNull := range 2 {
				output := standard
				called := custom == 1 && (kind == 5 || kind == 6 || kind >= 11)
				if called {
					output = `"custom"`
				}
				if nilAsNull == 1 && (kind == 8 || kind == 10) {
					output = "null"
				}
				rows = append(rows, fixture{kind, custom, nilAsNull, fmt.Sprintf("%t|%s", called, output)})
				fmt.Fprintln(&wire, kind, custom, nilAsNull)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-value-any", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-marshal-value-any-*")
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
	if err := os.Setenv("GOLEAN_MARSHAL_VALUE_ANY", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMarshalValueAny", "difftest/encoding/json/v2/marshal-value-any/testdata/any_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
