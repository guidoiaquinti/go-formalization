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
	NilTable bool
	Codes    [3]int
	Expected string
}

func expected(row fixture) string {
	var trace string
	found, ok := false, true
	if !row.NilTable {
		for i, code := range row.Codes {
			if code == 0 {
				continue
			}
			found = true
			trace += strconv.Itoa(i)
			if code != 3 {
				ok = code != 2 && code != 5
				text := fmt.Sprintf("%t:%s:%t", found, trace, ok)
				return text + "|" + text
			}
		}
	}
	before := fmt.Sprintf("%t:%s3:true", found, trace)
	if found {
		return before + "|" + before
	}
	return before + "|false:4:true"
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for first := range 6 {
		for second := range 6 {
			for third := range 6 {
				row := fixture{Codes: [3]int{first, second, third}}
				row.Expected = expected(row)
				rows = append(rows, row)
				fmt.Fprintln(&wire, 0, first, second, third)
			}
		}
	}
	nilTable := fixture{NilTable: true, Codes: [3]int{1, 1, 1}}
	nilTable.Expected = expected(nilTable)
	rows = append(rows, nilTable)
	fmt.Fprintln(&wire, 1, 1, 1, 1)
	for i, got := range check.LeanRows("godiff-json-v2-typed-arshalers-lookup", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-typed-arshalers-lookup-*")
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
	if err := os.Setenv("GOLEAN_TYPED_ARSHALERS_LOOKUP", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTypedArshalersLookup", "difftest/encoding/json/v2/typed-arshalers-lookup/testdata/lookup_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
