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
	Kind, Mode      int
	Merge           bool
	Input, Expected string
}

func expected(kind, mode, input int, merge bool) string {
	switch {
	case kind == 2:
		return `false|"fallback"|77|ok`
	case kind == 0 && mode == 1:
		return `true|"fallback"|77|ok`
	}
	initial, parsed, zero := "1", "2", "zero"
	if kind == 0 {
		initial, parsed, zero = "1000000000", "2000000000", "0"
	}
	if mode == 4 {
		return "true|format|" + initial + "|format"
	}
	if kind == 0 && mode == 0 {
		return "true|default|" + initial + "|default"
	}
	output := "1"
	if kind == 1 && mode < 2 {
		output = `"1970-01-01T00:00:01Z"`
	}
	switch input {
	case 0:
		return "true|" + output + "|" + parsed + "|ok"
	case 1:
		if merge {
			zero = initial
		}
		return "true|" + output + "|" + zero + "|ok"
	default:
		return "true|" + output + "|" + initial + "|type"
	}
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for kind := range 3 {
		for mode := range 5 {
			token := "2"
			if kind == 1 && mode < 2 {
				token = `"1970-01-01T00:00:02Z"`
			}
			for index, input := range []string{token, "null", "true"} {
				for merge := range 2 {
					rows = append(rows, fixture{kind, mode, merge == 1, input, expected(kind, mode, index, merge == 1)})
					fmt.Fprintln(&wire, kind, mode, index, merge)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-time-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-time-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_TIME_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeTimeArshaler", "difftest/encoding/json/v2/make-time-arshaler/testdata/time_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
