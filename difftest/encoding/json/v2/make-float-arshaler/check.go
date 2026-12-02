package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bits, Format, Mask, Initial int
	Input, Expected             string
}

func expected(row fixture, input int) string {
	texts := []string{"1.25", "-0", "NaN", "+Inf", "-Inf"}
	value := texts[row.Initial]
	output, status := value, "type"
	if row.Format == 2 {
		return "format|" + value + "|format"
	}
	quote, legacy, merge := row.Mask&1 != 0, row.Mask&2 != 0, row.Mask&4 != 0
	if row.Initial >= 2 {
		output = "nonfinite"
		if row.Format == 1 {
			output = strconv.Quote([]string{"NaN", "Infinity", "-Infinity"}[row.Initial-2])
		}
	} else if quote {
		output = strconv.Quote(output)
	}
	switch {
	case input == 0 || (input == 1 && quote && legacy):
		status = "ok"
		if !merge {
			value = "0"
		}
	case row.Format == 1 && input >= 6 && input <= 8:
		value, status = texts[input-4], "ok"
	case input == 2 || input == 4:
		if !quote {
			n, err := strconv.ParseFloat(row.Input, row.Bits)
			value, status = fmt.Sprint(n), "ok"
			if errors.Is(err, strconv.ErrRange) {
				status = "range"
			}
		}
	case quote && input != 10:
		if !legacy && input != 3 && input != 5 {
			status = "syntax"
			break
		}
		inner, _ := strconv.Unquote(row.Input)
		n, err := strconv.ParseFloat(inner, row.Bits)
		switch {
		case err == nil:
			value, status = fmt.Sprint(n), "ok"
		case errors.Is(err, strconv.ErrRange):
			if !legacy {
				value = fmt.Sprint(n)
			}
			status = "range"
		default:
			status = "syntax"
		}
	}
	return output + "|" + value + "|" + status
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	inputs := []string{"null", `"null"`, "1.25", `"1.25"`, "1e100", `"1e100"`,
		`"NaN"`, `"Infinity"`, `"-Infinity"`, `"+1.25"`, "true"}
	for _, bits := range []int{32, 64} {
		for format := range 3 {
			for mask := range 8 {
				for initial := range 5 {
					for index, input := range inputs {
						row := fixture{Bits: bits, Format: format, Mask: mask, Initial: initial, Input: input}
						row.Expected = expected(row, index)
						rows = append(rows, row)
						fmt.Fprintln(&wire, bits, format, mask&1, mask>>1&1, mask>>2&1, initial, index)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-float-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-float-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_FLOAT_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeFloatArshaler", "difftest/encoding/json/v2/make-float-arshaler/testdata/float_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
