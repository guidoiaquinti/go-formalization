package main

import (
	"bytes"
	jsonv1 "encoding/json"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var want []string
	for fixture, tc := range []struct {
		opts             []json.Options
		object           bool
		status, fragment string
	}{
		{nil, false, "ok", "raw"},
		{[]json.Options{jsontext.EscapeForHTML(true)}, false, "ok", "escaped"},
		{[]json.Options{jsontext.AllowDuplicateNames(true)}, true, "duplicate", ""},
		{[]json.Options{jsontext.AllowInvalidUTF8(true)}, true, "utf8", ""},
		{[]json.Options{jsontext.Multiline(true)}, false, "whitespace", ""},
		{[]json.Options{jsontext.Multiline(true), jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true)}, true, "duplicate", ""},
		{[]json.Options{jsonv1.ReportErrorsWithLegacySemantics(true)}, false, "legacy type", ""},
		{[]json.Options{nil}, false, "type", ""},
	} {
		var out bytes.Buffer
		enc := jsontext.NewEncoder(&out)
		if tc.object {
			if err := enc.WriteToken(jsontext.BeginObject); err != nil {
				log.Fatal(err)
			}
		}
		var value any = "<"
		if fixture >= 6 {
			value = make(chan int)
		}
		offset := enc.OutputOffset()
		err := json.MarshalEncode(enc, value, tc.opts...)
		status := "ok"
		if err != nil {
			var typ *jsonv1.UnsupportedTypeError
			switch {
			case errors.As(err, &typ):
				status = "legacy type"
			case strings.Contains(err.Error(), "cannot change duplicate name"):
				status = "duplicate"
			case strings.Contains(err.Error(), "cannot change UTF-8"):
				status = "utf8"
			case strings.Contains(err.Error(), "cannot change whitespace"):
				status = "whitespace"
			default:
				var semantic *json.SemanticError
				if !errors.As(err, &semantic) {
					log.Fatal(err)
				}
				status = "type"
			}
		}
		if status != tc.status || err != nil && enc.OutputOffset() != offset {
			log.Fatalf("fixture %d: err %v, offset %d (started at %d)", fixture, err, enc.OutputOffset(), offset)
		}
		opts := enc.Options()
		html, _ := json.GetOption(opts, jsontext.EscapeForHTML)
		dup, _ := json.GetOption(opts, jsontext.AllowDuplicateNames)
		utf, _ := json.GetOption(opts, jsontext.AllowInvalidUTF8)
		multi, _ := json.GetOption(opts, jsontext.Multiline)
		legacy, _ := json.GetOption(opts, jsonv1.ReportErrorsWithLegacySemantics)
		if html || dup || utf || multi || legacy {
			log.Fatalf("fixture %d: temporary options leaked", fixture)
		}
		if !tc.object {
			if err := json.MarshalEncode(enc, "<"); err != nil {
				log.Fatal(err)
			}
			expected := "\"<\"\n"
			if tc.fragment == "raw" {
				expected = "\"<\"\n" + expected
			} else if tc.fragment == "escaped" {
				expected = "\"\\u003c\"\n" + expected
			}
			if out.String() != expected {
				log.Fatalf("fixture %d: output %q, want %q", fixture, out.String(), expected)
			}
		}
		fmt.Fprintln(&wire, fixture)
		want = append(want, fmt.Sprintf("%s|%s|false", tc.status, tc.fragment))
	}
	for i, got := range check.LeanRows("godiff-json-v2-marshal-encode", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d MarshalEncode cases passed\n", len(want))
}
