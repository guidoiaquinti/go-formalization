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
	Array, Legacy         bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, array := range []bool{false, true} {
		prefix, delimiter, pointer, suffix, count := "", "", "", "", -1
		if array {
			prefix, delimiter, pointer, suffix, count = "[null", ",", "/1", "]", 1
		}
		for _, space := range []string{"", " \t\n"} {
			for _, value := range []string{"true", "null", "[false]", "tX"} {
				unread := delimiter + space + value + " " + delimiter + " false" + suffix
				offset := len(prefix)
				pos := offset + len(delimiter) + len(space)
				for legacy := range 2 {
					after, next := offset, value
					if value == "tX" {
						next = ""
					} else if legacy == 1 {
						after, next = pos+len(value), "false"
					}
					expected := fmt.Sprintf("%d|%s|%d|unexpected|%d", pos, pointer, legacy*int(value[0]), after)
					malformed := 0
					if value == "tX" {
						malformed = 1
						if legacy == 1 {
							expected = fmt.Sprintf("syntax|%d", offset)
						}
					}
					rows = append(rows, fixture{prefix + unread, expected, next, array, legacy == 1})
					fmt.Fprint(&wire, count, " ", offset, " ", legacy, " ", value[0], " ", len(value), " ", malformed)
					for _, b := range []byte(unread) {
						fmt.Fprint(&wire, " ", b)
					}
					fmt.Fprintln(&wire)
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-error-before-skipping", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-error-before-skipping-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_ERROR_BEFORE_SKIPPING", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalErrorBeforeSkipping", "difftest/encoding/json/v2/unmarshal-error-before-skipping/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
