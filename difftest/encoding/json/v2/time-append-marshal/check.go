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
	Index, Mode      int
	Prefix, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(index, mode int, token, status string) {
		for i, prefix := range []string{"", "pre:"} {
			want := token
			if status == "ok" {
				want = prefix + token
			}
			rows = append(rows, fixture{index, mode, prefix, want + "|" + status})
			fmt.Fprintln(&wire, index, mode, i)
		}
	}
	for i, tc := range []struct{ token, year, status string }{
		{"1969-12-31T23:59:59Z", "1969", "ok"},
		{"2001-02-03T04:05:06+05:30", "2001", "ok"},
		{"2001-02-03T04:05:06+24:00", "2001", "zone"},
		{"2001-02-03T04:05:06-24:00", "2001", "zone"},
		{"2001-02-03T04:05:06+100:00", "2001", "zone"},
		{"10000-02-03T04:05:06Z", "10000", "year"},
	} {
		nano := tc.token
		if i == 0 {
			nano = "1969-12-31T23:59:59.999999999Z"
		}
		add(i, 0, nano, tc.status)
		add(i, 1, tc.token, tc.status)
		add(i, 2, tc.year, "ok")
	}
	for i, token := range []string{"-0.000000001", "-0.000001", "-0.001", "-1"} {
		add(0, i+3, token, "ok")
	}
	for i, got := range check.LeanRows("godiff-json-v2-time-append-marshal", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-time-append-marshal-*")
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
	if err := os.Setenv("GOLEAN_TIME_APPEND_MARSHAL", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanTimeAppendMarshal", "difftest/encoding/json/v2/time-append-marshal/testdata/time_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
