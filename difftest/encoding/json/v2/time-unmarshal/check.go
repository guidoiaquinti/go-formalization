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
	Mode            int
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(mode, index int, input, value, status string) {
		rows = append(rows, fixture{mode, input, value + "|" + status})
		fmt.Fprint(&wire, mode, " ", index)
		for _, b := range []byte(input) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for i, tc := range []struct{ input, value, status string }{
		{"1970-01-01T00:00:00Z", "0:0", "ok"},
		{"1970-01-01T1:02:03Z", "3723:0", "hour"},
		{"1970-01-01T00:00:00,125Z", "0:125000000", "comma"},
		{"1970-01-01T00:00:00+24:00", "-86400:0", "zone-hour"},
		{"1970-01-01T00:00:00+00:60", "-3600:0", "zone-minute"},
		{"1970-01-01T00:00:00+25:00", "zero", "parse"},
	} {
		add(0, i, tc.input, tc.value, tc.status)
		loose := "ok"
		if tc.status == "parse" {
			loose = "parse"
		}
		add(1, i, tc.input, tc.value, loose)
	}
	add(2, 0, "1970/01/01", "0:0", "ok")
	add(2, 1, "1970-01-01", "zero", "parse")
	for i, value := range []string{"1000:0", "1:0", "0:1000000", "0:1000"} {
		add(i+3, 0, "1000", value, "ok")
		add(i+3, 1, "-0", "zero", "range")
		add(i+3, 2, "bad", "zero", "syntax")
	}
	for i, got := range check.LeanRows("godiff-json-v2-time-unmarshal", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-time-unmarshal-*")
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
	if err := os.Setenv("GOLEAN_TIME_UNMARSHAL", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTimeArshalerUnmarshal", "difftest/encoding/json/v2/time-unmarshal/testdata/time_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
