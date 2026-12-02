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
	Valid, Legacy, Last, Custom int
	Input, Expected             string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for source, input := range []string{"  ", "7", "7 8", `"wrong"`} {
		for valid := range 2 {
			for legacy := range 2 {
				for last := range 2 {
					for custom := range 2 {
						value, offset, called, status := 19, 0, false, "ok"
						switch {
						case valid == 0:
							status = "reference"
						case input == "  ":
							status = "eof"
							if last == 1 {
								status = "unexpected"
							}
						case input == "7 8" && legacy == 1 && last == 1:
							status = "syntax"
						default:
							offset = 1
							if input == `"wrong"` {
								offset = len(input)
							}
							switch {
							case custom == 1:
								value, called = 42, true
							case input == `"wrong"`:
								status = "type"
							default:
								value = 7
							}
							if input == "7 8" && last == 1 {
								status = "syntax"
							}
						}
						expected := fmt.Sprintf("%d|%d|%t|%s", value, offset, called, status)
						rows = append(rows, fixture{valid, legacy, last, custom, input, expected})
						fmt.Fprintln(&wire, valid, legacy, last, custom, source)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-internal-unmarshal-decode", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-internal-unmarshal-decode-*")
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
	if err := os.Setenv("GOLEAN_INTERNAL_UNMARSHAL_DECODE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanInternalUnmarshalDecode", "difftest/encoding/json/v2/internal-unmarshal-decode/testdata/decode_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
