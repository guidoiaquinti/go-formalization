package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Count, Offset, Comma, Multiline, Cause int
	Expected                               string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for count := -1; count <= 2; count++ {
		for comma := range 2 {
			for multiline := range 2 {
				offset, step, pointer := 0, 0, ""
				if count >= 0 {
					pointer = "/" + strconv.Itoa(count)
					step = 4 * multiline
					offset = 1 + count*(4+step) + max(count-1, 0)*(1+comma)
					if count > 0 {
						step += 1 + comma
					}
				}
				for cause, label := range []string{"nil", "unexpected", "wrapped", "ordinary"} {
					expected := fmt.Sprintf("%d|%s|%s", offset+step, pointer, label)
					rows = append(rows, fixture{count, offset, comma, multiline, cause, expected})
					fmt.Fprintln(&wire, count, offset, comma, multiline, cause)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-error-before", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-marshal-error-before-*")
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
	if err := os.Setenv("GOLEAN_MARSHAL_ERROR_BEFORE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMarshalErrorBefore", "difftest/encoding/json/v2/marshal-error-before/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
