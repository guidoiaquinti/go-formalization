package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	for i, tc := range []struct {
		source, expected string
		skip             int
		useNumber, peek  bool
	}{
		{"null", "null", 0, false, false},
		{"false", "false", 0, false, false},
		{"true", "true", 0, false, false},
		{`"\u0078"`, "string x", 0, false, false},
		{"1.25", "float 1.25", 0, false, false},
		{"1.25", "number 1.25", 0, true, false},
		{"1e999", "number type 1e999", 0, false, false},
		{"[]", "delim [", 0, false, false},
		{"[]", "delim ]", 1, false, false},
		{"[1, ", "eof", 2, false, false},
		{"tr", "unexpected EOF", 0, false, false},
		{"", "eof", 0, false, false},
		{"!", "syntax", 0, false, true},
	} {
		d := json.NewDecoder(strings.NewReader(tc.source))
		if tc.useNumber {
			d.UseNumber()
		}
		for range tc.skip {
			if _, err := d.Token(); err != nil {
				log.Fatal(err)
			}
		}
		if tc.peek && !d.More() {
			log.Fatal("peek did not retain the syntax failure")
		}
		value, err := d.Token()
		got := ""
		var syntax *json.SyntaxError
		var number *json.UnmarshalTypeError
		switch {
		case err == io.EOF:
			got = "eof"
		case err == io.ErrUnexpectedEOF:
			got = "unexpected EOF"
		case errors.As(err, &syntax):
			got = "syntax"
		case errors.As(err, &number):
			got = "number type " + strings.TrimPrefix(number.Value, "number ")
			if !strings.HasPrefix(number.Value, "number ") || number.Offset != int64(len(tc.source)) || number.Type.Kind().String() != "float64" {
				log.Fatalf("wrong number error details: %+v", number)
			}
		case err != nil:
			log.Fatal(err)
		default:
			switch v := value.(type) {
			case nil:
				got = "null"
			case bool:
				got = fmt.Sprint(v)
			case string:
				got = "string " + v
			case float64:
				got = fmt.Sprint("float ", v)
			case json.Number:
				got = "number " + v.String()
			case json.Delim:
				got = "delim " + v.String()
			}
		}
		if got != tc.expected {
			log.Fatalf("source %q: Go %q, want %q", tc.source, got, tc.expected)
		}
		if tc.peek {
			if _, again := d.Token(); again != err {
				log.Fatalf("cached error changed: %v, %v", err, again)
			}
		}
		fmt.Fprintln(&wire, i)
		want = append(want, tc.expected)
	}
	for i, got := range check.LeanRows("godiff-json-decoder-token", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Decoder.Token fixtures passed\n", len(want))
}
