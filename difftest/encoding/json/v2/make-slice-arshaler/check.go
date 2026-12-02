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
	State, Mask     int
	Input, Expected string
}

func expected(index, state, mask int) string {
	first, second := 0, 0
	if state != 0 && mask&1 != 0 {
		first, second = 7, 8
	}
	switch index {
	case 0:
		return "nil|ok"
	case 1:
		return []string{"nil", "[]", "[7]"}[state] + "|type"
	case 2:
		return "[]|ok"
	case 3:
		return fmt.Sprintf("[%d,2]|ok", first)
	case 4:
		if mask&2 != 0 {
			return fmt.Sprintf("[1,%d,3]|element", second)
		}
		return fmt.Sprintf("[1,%d]|element", second)
	case 5:
		return "[1,2,0]|ok"
	default:
		return fmt.Sprintf("[%d]|element", first)
	}
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range []string{"null", "{}", "[]", "[null,2]", "[1,true,3]", "[1,2,null]", "[true]"} {
		for state := range 3 {
			for mask := range 4 {
				rows = append(rows, fixture{state, mask, input, expected(index, state, mask)})
				fmt.Fprintln(&wire, index, state, mask&1, mask>>1&1)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-slice-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-slice-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_SLICE_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeSliceArshaler", "difftest/encoding/json/v2/make-slice-arshaler/testdata/slice_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
