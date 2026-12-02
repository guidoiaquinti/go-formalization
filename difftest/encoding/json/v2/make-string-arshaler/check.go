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
	Flags           [5]int
	Initial         string
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for mask := range 32 {
		var flags [5]int
		for i := range flags {
			flags[i] = mask >> i & 1
		}
		tag, stringify, legacy, format, merge := flags[0], flags[1], flags[2], flags[3], flags[4]
		for initialIndex, initial := range []string{"", `a"b`} {
			for code, input := range []string{"null", `"plain"`, strconv.Quote(strconv.Quote(`a"b`)), `"\"null\""`, "17"} {
				out := strconv.Quote(initial)
				result, status := initial, "type"
				nullValue := ""
				if merge == 1 {
					nullValue = initial
				}
				switch {
				case tag == 1 && stringify == 0 && legacy == 0:
					out, status = "tag", "tag"
				case format == 1:
					out, status = "format", "format"
				case tag*stringify == 1:
					out = strconv.Quote(out)
					switch code {
					case 0, 3:
						result, status = nullValue, "ok"
					case 1:
						status = "syntax"
					case 2:
						result, status = `a"b`, "ok"
					}
				default:
					switch code {
					case 0:
						result, status = nullValue, "ok"
					case 1, 2, 3:
						result, _ = strconv.Unquote(input)
						status = "ok"
					}
				}
				expected := fmt.Sprintf("%s|%s|%s", out, result, status)
				rows = append(rows, fixture{flags, initial, input, expected})
				fmt.Fprintln(&wire, tag, stringify, legacy, format, merge, initialIndex, code)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-string-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-string-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_STRING_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeStringArshaler", "difftest/encoding/json/v2/make-string-arshaler/testdata/string_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
