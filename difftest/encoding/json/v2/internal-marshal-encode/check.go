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
	Shape, Mode, Initial int
	Expected             string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for shape := range 4 {
		for mode := range 4 {
			for _, initial := range []int{-1, 0, 7} {
				value, called, output := initial, false, "null"
				if shape >= 2 {
					called = mode != 0
					output = strconv.Itoa(initial)
					if mode == 1 {
						output = strconv.Itoa(initial + 1)
					} else if mode == 2 {
						output = "callback"
					}
					if shape == 3 && (mode == 1 || mode == 2) {
						value++
					}
				}
				expected := fmt.Sprintf("%d|%t|%s", value, called, output)
				rows = append(rows, fixture{shape, mode, initial, expected})
				fmt.Fprintln(&wire, shape, mode, initial)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-internal-marshal-encode", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-internal-marshal-encode-*")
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
	if err := os.Setenv("GOLEAN_INTERNAL_MARSHAL_ENCODE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanInternalMarshalEncode", "difftest/encoding/json/v2/internal-marshal-encode/testdata/encode_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
