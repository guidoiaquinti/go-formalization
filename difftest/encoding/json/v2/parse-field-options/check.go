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
	Tag, Expected               string
	Exported, Anonymous, Tagged bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	tests := []struct {
		tag, name, format string
		casing, flags     int
		invalid           bool
	}{
		{"", "", "", 0, 0, false},
		{"", "", "", 0, 0, false},
		{"-", "", "", 0, 0, false},
		{"-,string", "-", "", 0, 8, false},
		{"member", "member", "", 0, 0, false},
		{"a b", "a b", "", 0, 0, false},
		{"<name>", "<name>", "", 0, 0, false},
		{"'quoted'", "", "", 0, 0, true},
		{",embed,omitzero,omitempty,string", "", "", 0, 15, false},
		{"m,case:ignore", "m", "", 1, 0, false},
		{",case:strict", "", "", 2, 0, false},
		{",case:ignore,case:strict", "", "", 3, 0, true},
		{",case:wrong", "", "", 0, 0, true},
		{",case", "", "", 0, 0, true},
		{",omitempty,omitempty", "", "", 0, 4, true},
		{",omit_Empty", "", "", 0, 0, true},
		{",unknown", "", "", 0, 0, false},
		{",format:'a,b'", "", "a,b", 0, 0, false},
		{",format:hex,string", "", "hex", 0, 8, true},
		{"m,", "m", "", 0, 0, true},
	}
	for i, tc := range tests {
		tagged := i != 0
		for export := range 2 {
			for anonymous := range 2 {
				ignored := tc.tag == "-" || export == 0 && anonymous == 0
				name, quoted, hasName := tc.name, "", tc.name != ""
				casing, flags, format, invalid := tc.casing, tc.flags, tc.format, tc.invalid
				if ignored {
					name, hasName, casing, flags, format = "", false, 0, 0, ""
					invalid = tc.tag != "-" && tagged
				} else {
					if !hasName {
						name = "Field"
					}
					quoted = strconv.Quote(name)
				}
				want := fmt.Sprintf("%s|%s|%t|%t|%d|%d|%s|%t|%t",
					name, quoted, hasName, strings.ContainsAny(name, "<>&"), casing, flags, format, ignored, invalid)
				rows = append(rows, fixture{tc.tag, want, export == 1, anonymous == 1, tagged})
				tagMarker := 0
				if tagged {
					tagMarker = 1
				}
				fmt.Fprint(&wire, export, " ", anonymous, " ", tagMarker)
				for _, b := range []byte(tc.tag) {
					fmt.Fprint(&wire, " ", b)
				}
				fmt.Fprintln(&wire)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-parse-field-options", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-parse-field-options-*")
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
	if err := os.Setenv("GOLEAN_PARSE_FIELD_OPTIONS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanParseFieldOptions", "difftest/encoding/json/v2/parse-field-options/testdata/fields_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
