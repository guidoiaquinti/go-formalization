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
	Initial         bool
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
		for initial := range 2 {
			for code, input := range []string{"null", "true", "false", `"true"`, `"false"`, `"null"`, `"bad"`, "17", "[]"} {
				out := strconv.FormatBool(initial == 1)
				result, status := initial == 1, "type"
				nullValue := merge == 1 && initial == 1
				switch {
				case tag == 1 && stringify == 0 && legacy == 0:
					out, status = "tag", "tag"
				case format == 1:
					out, status = "format", "format"
				case tag*stringify == 1:
					out = strconv.Quote(out)
					switch code {
					case 0, 5:
						result, status = nullValue, "ok"
					case 3, 4:
						result, status = code == 3, "ok"
					case 6:
						status = "syntax"
					}
				default:
					switch code {
					case 0:
						result, status = nullValue, "ok"
					case 1, 2:
						result, status = code == 1, "ok"
					}
				}
				expected := fmt.Sprintf("%s|%t|%s", out, result, status)
				rows = append(rows, fixture{flags, initial == 1, input, expected})
				fmt.Fprintln(&wire, tag, stringify, legacy, format, merge, initial, code)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-bool-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-bool-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_BOOL_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeBoolArshaler", "difftest/encoding/json/v2/make-bool-arshaler/testdata/bool_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
