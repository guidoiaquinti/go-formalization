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
	Array, Offset, Legacy, Cause int
	Input, Value, Expected       string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for array := range 2 {
		prefix, pointer := "", ""
		if array == 1 {
			prefix, pointer = "[null,", "/1"
		}
		for _, space := range []string{"", " \t\n"} {
			for _, value := range []string{"true", "null", `"\u0073"`, "-12.5", "[false]", `{"a":1}`} {
				start := len(prefix) + len(space)
				end := start + len(value)
				kind := value[0]
				if kind == '-' {
					kind = '0'
				}
				for legacy := range 2 {
					position := start
					if legacy == 1 {
						position = end
						if kind == '[' || kind == '{' {
							position = start + 1
						}
					}
					for cause, label := range []string{"unexpected", "wrapped"} {
						retained := ""
						if kind == '"' || kind == '0' {
							retained = value
						}
						expected := fmt.Sprintf("%d|%s|%d|%s|%s", position, pointer, kind, label, retained)
						rows = append(rows, fixture{array, end, legacy, cause, prefix + space + value, value, expected})
						fmt.Fprint(&wire, array, " ", end, " ", legacy, " ", cause)
						for _, b := range []byte(value) {
							fmt.Fprint(&wire, " ", b)
						}
						fmt.Fprintln(&wire)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-error-after-with-value", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-error-after-with-value-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_ERROR_AFTER_WITH_VALUE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalErrorAfterWithValue", "difftest/encoding/json/v2/unmarshal-error-after-with-value/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
