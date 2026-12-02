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
	State          int
	Input          string
	Legacy, Custom bool
	Expected       string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	tests := [2][5][3]string{
		{
			{"nil|ok", "float64:3|ok", "string:x|ok"},
			{"nil|ok", "int:3|ok", "int:7|type"},
			{"nil|ok", "*int:3|ok", "*int:7|type"},
			{"nil|ok", "**int:3|ok", "**int:7|type"},
			{"nil|ok", "*int:3|ok", "*int:0|type"},
		},
		{
			{"nil|ok", "float64:3|ok", "string:x|ok"},
			{"nil|ok", "float64:3|ok", "string:x|ok"},
			{"nil|ok", "*int:3|ok", "*int:7|type"},
			{"**int:nil|ok", "**int:3|ok", "**int:7|type"},
			{"nil|ok", "float64:3|ok", "string:x|ok"},
		},
	}
	for legacy, states := range tests {
		for state, expectations := range states {
			for input, expected := range expectations {
				rows = append(rows, fixture{state, []string{"null", "3", `"x"`}[input], legacy == 1, false, expected})
				fmt.Fprintln(&wire, state, input, legacy, 0)
			}
		}
	}
	rows = append(rows, fixture{1, "3", false, true, "int:42|custom"})
	fmt.Fprintln(&wire, 1, 1, 0, 1)
	for i, got := range check.LeanRows("godiff-json-v2-make-interface-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-interface-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_INTERFACE_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeInterfaceArshaler", "difftest/encoding/json/v2/make-interface-arshaler/testdata/interface_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
