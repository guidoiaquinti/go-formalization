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
	Input, Expected, Next string
	Count                 int
	Legacy                bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, test := range []struct {
		input, modern, old, modernNext, oldNext string
		count                                   int
	}{
		{"[true] false", "0||91|unexpected|1", "1||91|unexpected|6", "true", "false", 1},
		{"[[null]] false", "0||91|unexpected|1", "1||91|unexpected|8", "[null]", "false", 1},
		{"[true, tX]", "0||91|unexpected|1", "syntax|5", "true", "", 1},
		{"[true, false]", "1|/0|116|unexpected|5", "5|/0|116|unexpected|5", "false", "false", 2},
		{"true false", "0||116|unexpected|4", "4||116|unexpected|4", "false", "false", 1},
	} {
		for legacy := range 2 {
			expected, next := test.modern, test.modernNext
			if legacy == 1 {
				expected, next = test.old, test.oldNext
			}
			rows = append(rows, fixture{test.input, expected, next, test.count, legacy == 1})
			fmt.Fprint(&wire, legacy, " ", test.count)
			for _, b := range []byte(test.input) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-error-after-skipping", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-error-after-skipping-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_ERROR_AFTER_SKIPPING", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalErrorAfterSkipping", "difftest/encoding/json/v2/unmarshal-error-after-skipping/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
