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
	Mask            int
	Input, Expected string
}

func expected(index, mask int) string {
	merge, anyLength, legacy := mask&1 != 0, mask&2 != 0, mask&4 != 0
	first, second := 0, 0
	if merge {
		first, second = 7, 8
	}
	lengthError := func(class string) string {
		if anyLength {
			return "ok"
		}
		return class
	}
	switch index {
	case 0:
		return fmt.Sprintf("%d,%d|ok", first, second)
	case 1:
		return "7,8|type"
	case 2:
		return "0,0|" + lengthError("underflow")
	case 3:
		return "1,0|" + lengthError("underflow")
	case 4:
		return "1,2|ok"
	case 5:
		return "1,2|" + lengthError("overflow")
	case 6:
		if legacy {
			return fmt.Sprintf("%d,2|element", first)
		}
		return fmt.Sprintf("%d,8|element", first)
	case 7:
		if legacy && !anyLength {
			return fmt.Sprintf("1,%d|overflow", second)
		}
		return fmt.Sprintf("1,%d|element", second)
	default:
		return fmt.Sprintf("%d,2|ok", first)
	}
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range []string{"null", "{}", "[]", "[1]", "[1,2]", "[1,2,3]", "[true,2]", "[1,true,3]", "[null,2]"} {
		for mask := range 8 {
			rows = append(rows, fixture{mask, input, expected(index, mask)})
			fmt.Fprintln(&wire, index, mask&1, mask>>1&1, mask>>2&1)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-array-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-array-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_ARRAY_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeArrayArshaler", "difftest/encoding/json/v2/make-array-arshaler/testdata/array_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
