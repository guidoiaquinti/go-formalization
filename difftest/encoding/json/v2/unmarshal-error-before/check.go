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
	Count, Offset, Legacy, Cause int
	Input, Value, Expected       string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for count := -1; count <= 1; count++ {
		prefix, delimiter, pointer, suffix := "", "", "", ""
		if count >= 0 {
			prefix, pointer, suffix = "[", "/"+strconv.Itoa(count), "]"
			if count == 1 {
				prefix += "null"
				delimiter = ","
			}
		}
		for _, space := range []string{"", " \t\n"} {
			for _, value := range []string{"true", "null", `"s"`} {
				unread := delimiter + space + value + suffix
				for legacy := range 2 {
					for cause, label := range []string{"nil", "unexpected", "wrapped", "ordinary"} {
						expected := fmt.Sprintf("%d|%s|%d|%s", len(prefix)+len(delimiter)+len(space),
							pointer, legacy*int(value[0]), label)
						rows = append(rows, fixture{count, len(prefix), legacy, cause, prefix + unread, value, expected})
						fmt.Fprint(&wire, count, " ", len(prefix), " ", legacy, " ", value[0], " ", cause)
						for _, b := range []byte(unread) {
							fmt.Fprint(&wire, " ", b)
						}
						fmt.Fprintln(&wire)
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-error-before", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-unmarshal-error-before-*")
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
	if err := os.Setenv("GOLEAN_UNMARSHAL_ERROR_BEFORE", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanUnmarshalErrorBefore", "difftest/encoding/json/v2/unmarshal-error-before/testdata/error_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
