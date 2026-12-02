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
	Fixed           bool
	Mask            int
	Input, Expected string
}

func expected(index int, fixed bool, mask int) string {
	switch index {
	case 0:
		if !fixed {
			return "nil|ok"
		}
		if mask&1 != 0 {
			return "[7,8]|ok"
		}
		return "[0,0]|ok"
	case 1:
		return "[7,8]|type"
	case 6:
		if mask&4 == 0 {
			return "[1,8]|newline"
		}
	case 7:
		return "[7,8]|alphabet"
	}
	if !fixed {
		return map[int]string{2: "[]", 3: "[1]", 4: "[1,2]", 5: "[1,2,3]", 6: "[1]"}[index] + "|ok"
	}
	status := "length"
	if index == 4 || mask&2 != 0 {
		status = "ok"
	}
	return map[int]string{2: "[0,0]", 3: "[1,0]", 4: "[1,2]", 5: "[1,2]", 6: "[1,0]"}[index] + "|" + status
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for index, input := range []string{"null", "true", `""`, `"AQ=="`, `"AQI="`, `"AQID"`, `"\nAQ=="`, `"?"`} {
		for fixed := range 2 {
			for mask := range 8 {
				rows = append(rows, fixture{fixed == 1, mask, input, expected(index, fixed == 1, mask)})
				fmt.Fprintln(&wire, index, fixed, mask&1, mask>>1&1, mask>>2&1)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-bytes-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-bytes-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_BYTES_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeBytesArshaler", "difftest/encoding/json/v2/make-bytes-arshaler/testdata/bytes_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
