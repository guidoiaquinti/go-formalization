package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Format, Expected string
	Mode             int
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, format := range []string{"", "unsupported", "\"\t", "µ", "\xff"} {
		var octets []string
		for _, b := range []byte("invalid format flag " + strconv.Quote(format)) {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		cause := strings.Join(octets, ",")
		for mode, expected := range []string{
			"marshal bool 0 0 0||" + cause,
			"unmarshal bool 0 1 0||" + cause,
			"unmarshal bool 116 1 5||" + cause,
			"syntax 0",
		} {
			rows = append(rows, fixture{format, expected, mode})
			fmt.Fprint(&wire, mode)
			for _, b := range []byte(format) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-invalid-format-error", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-invalid-format-error-*")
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
	if err := os.Setenv("GOLEAN_INVALID_FORMAT_ERROR", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanInvalidFormatError", "difftest/encoding/json/v2/invalid-format-error/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
