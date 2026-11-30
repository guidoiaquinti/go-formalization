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
	Data, Location, Label, Literal, Tail, Prefix, Want string
}

type expectation struct {
	runeQuote, firstBytes, escapeLabel, message string
	consumed                                    int
	err                                         string
}

func main() {
	rows := []struct {
		fixture
		expectation
		field       int
		alternative string
	}{
		{fixture{Data: "", Label: "example", Literal: "null", Tail: "\"\""}, expectation{"'�'", "", "escape sequence", "invalid example ``", 0, "unexpected EOF"}, 0, octets("''")},
		{fixture{Data: "\xffx", Location: "at start ", Label: "character", Literal: "x", Tail: "[\"old\", \"\\\"\"", Prefix: "[\"old\", "},
			expectation{"'\\xff'", "\xff", "escape sequence", "invalid character \"\\xffx\" at start", 0, "invalid character '\\xff' in literal x (expecting 'x')"}, 1, record("character", "�", "at start ")},
		{fixture{Data: "éX", Location: "here  ", Label: "label", Literal: "ét", Tail: "[  \"a\\\\\"", Prefix: "[  "},
			expectation{"'é'", "é", "escape sequence", "invalid label `éX` here ", 2, "invalid character 'X' in literal ét (expecting 't')"}, 3, octets("invalid label `éX` here")},
		{fixture{Data: "abcdef", Label: "entry", Literal: "abc", Tail: "\"tail\""},
			expectation{"'a'", "a", "escape sequence", "invalid entry `abcdef`", 3, ""}, 2, record("surrogate pair", "abcdef", "in string")},
		{fixture{Data: "abcdefg", Label: "entry", Literal: "abcdefgh", Tail: "[\"past\", \"end\"", Prefix: "[\"past\", "},
			expectation{"'a'", "a", "surrogate pair", "invalid entry `abcdefg`", 7, "unexpected EOF"}, 2, record("escape sequence", "abcdefg", "in string")},
		{fixture{Data: "a\u2003b", Label: "context", Literal: "", Tail: "\"\\u2028\""},
			expectation{"'a'", "a", "escape sequence", "invalid context \"a\\u2003b\"", 0, ""}, 3, octets("invalid context `a\u2003b`")},
		{fixture{Data: "\u2028", Label: "character", Literal: "\u2028", Tail: "[\"x\"", Prefix: "["},
			expectation{"'\\u2028'", "\u2028", "escape sequence", "invalid character '\\u2028'", 3, ""}, 0, octets("'\u2028'")},
		{fixture{Data: "\ufffd", Label: "character", Literal: "", Tail: "\"x\""},
			expectation{"'�'", "�", "escape sequence", "invalid character '�'", 0, ""}, 0, octets("'\\xef'")},
		{fixture{Data: "'", Label: "character", Literal: "'", Tail: "[  \"tail\"", Prefix: "[  "},
			expectation{"'\\''", "'", "escape sequence", "invalid character '\\''", 1, ""}, 5, octets("[  \"")},
		{fixture{Data: "é", Label: "character", Literal: "ê", Tail: "\"tail\""},
			expectation{"'é'", "é", "escape sequence", "invalid character 'é'", 1, "invalid character '\\xa9' in literal ê (expecting 'ª')"}, 4, "0:" + octets("invalid character 'é' in literal ê (expecting 'ê')")},
	}
	f, err := os.CreateTemp("", "golean-jsonwire-diagnostics-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for i := range rows {
		row := &rows[i]
		e := row.expectation
		row.Want = strings.Join([]string{
			octets(e.runeQuote), record("character", e.firstBytes, row.Location),
			record(e.escapeLabel, row.Data, "in string"), octets(e.message),
			fmt.Sprintf("%d:%s", e.consumed, octets(e.err)), octets(row.Prefix),
		}, "|")
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, 0)
		for _, part := range []string{row.Data, row.Location, row.Label, row.Literal, row.Tail} {
			fmt.Fprint(&input, " -2")
			for _, b := range []byte(part) {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_DIAGNOSTICS", f.Name()))
	const base = "difftest/encoding/json/internal/jsonwire/diagnostics/"
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireDiagnosticsIndependent", base+"testdata/diagnostics_test.go", base+"review/testdata/identity_test.go"))
	for i, got := range check.LeanRows("godiff-jsonwire-diagnostics", len(rows), &input) {
		row := rows[i]
		if got != row.Want || strings.Split(got, "|")[row.field] == row.alternative {
			log.Fatalf("row %d: got %q, want %q, alternative field %d=%q", i, got, row.Want, row.field, row.alternative)
		}
	}
	log.Printf("%d literal native and Lean cases rejected %d alternatives", len(rows), len(rows))
}

func octets(s string) string {
	cells := make([]string, len(s))
	for i, b := range []byte(s) {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func record(label, what, where string) string {
	return strings.Join([]string{octets(label), octets(what), octets(where)}, ":")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
