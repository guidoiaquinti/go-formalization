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
	Input, Expected string
	Length          int
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	sorted := "{ \"a\":true,\t\"b\":null }"
	for mode, trial := range []struct {
		input, output string
		reordered     bool
	}{
		{sorted, sorted, false},
		{"{ \"b\":null,\t\"a\":true }", sorted, true},
		{"{ \"a\":true,\t\"a\":true }", "{ \"a\":true,\t\"a\":true }", true},
		{"{ }", "{ }", false},
	} {
		for _, length := range []int{0, 1, 100} {
			for boxed := range 2 {
				input, output := trial.input, trial.output
				scratch := length
				if trial.reordered {
					scratch = max(length, len(output)-3)
				}
				if boxed == 1 {
					input, output = "["+input+"]", "["+output+"]"
				}
				expected := fmt.Sprintf("%d|%d|%s", 5+len(output), scratch, output)
				rows = append(rows, fixture{input, expected, length})
				fmt.Fprintln(&wire, mode, length, boxed)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-reorder-objects-from-decoder", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-reorder-objects-from-decoder-*")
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
	if err := os.Setenv("GOLEAN_REORDER_OBJECTS_FROM_DECODER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanReorderObjectsFromDecoder", "difftest/encoding/json/jsontext/reorder-objects-from-decoder/testdata/decoder_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
