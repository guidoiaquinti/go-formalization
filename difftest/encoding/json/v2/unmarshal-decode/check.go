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
		options []json.Options
		object  bool
		status  string
		value   int
	}{
		{nil, false, "ok", 0},
		{[]json.Options{json.MatchCaseInsensitiveNames(true)}, false, "ok", 7},
		{[]json.Options{jsontext.AllowDuplicateNames(true)}, true, "duplicate", 0},
		{[]json.Options{jsontext.AllowInvalidUTF8(true)}, true, "utf8", 0},
		{[]json.Options{jsontext.AllowInvalidUTF8(true), jsontext.AllowDuplicateNames(true)}, true, "duplicate", 0},
		{[]json.Options{jsonv1.ReportErrorsWithLegacySemantics(true)}, false, "legacy type", 0},
		{[]json.Options{nil}, false, "type", 0},
	} {
		source := `{"n":7} {"n":8}`
		if tc.object {
			source = `{"key":1}`
		} else if fixture >= 5 {
			source = `"bad" {"n":8}`
		}
		d := jsontext.NewDecoder(strings.NewReader(source))
		if tc.object {
			if _, err := d.ReadToken(); err != nil {
				log.Fatal(err)
			}
		}
		start := d.InputOffset()
		var value struct{ N int }
		var key string
		var dest any = &value
		if tc.object {
			dest = &key
		} else if fixture >= 5 {
			dest = &value.N
		}
		err := json.UnmarshalDecode(d, dest, tc.options...)
		status := "ok"
		if err != nil {
			var old *jsonv1.UnmarshalTypeError
			var semantic *json.SemanticError
			switch {
			case errors.As(err, &old):
				status = "legacy type"
			case strings.Contains(err.Error(), "cannot change duplicate name"):
				status = "duplicate"
			case strings.Contains(err.Error(), "cannot change UTF-8"):
				status = "utf8"
			case errors.As(err, &semantic):
				status = "type"
			default:
				log.Fatal(err)
			}
		}
		if status != tc.status || value.N != tc.value || key != "" ||
			(tc.object && d.InputOffset() != start) {
			log.Fatalf("fixture %d: value %d, key %q, offset %d, error %v", fixture, value.N, key, d.InputOffset(), err)
		}
		opts := d.Options()
		match, _ := json.GetOption(opts, json.MatchCaseInsensitiveNames)
		dup, _ := json.GetOption(opts, jsontext.AllowDuplicateNames)
		utf, _ := json.GetOption(opts, jsontext.AllowInvalidUTF8)
		legacy, _ := json.GetOption(opts, jsonv1.ReportErrorsWithLegacySemantics)
		if match || dup || utf || legacy {
			log.Fatalf("fixture %d: temporary options leaked", fixture)
		}
		if tc.object {
			if err := json.UnmarshalDecode(d, &key); err != nil || key != "key" {
				log.Fatalf("fixture %d: rejected call consumed key: %q, %v", fixture, key, err)
			}
		} else {
			var next struct{ N int }
			if err := json.UnmarshalDecode(d, &next); err != nil || next.N != 0 {
				log.Fatalf("fixture %d: wrong continuation %+v, %v", fixture, next, err)
			}
		}
		fmt.Fprintln(&wire, fixture)
		want = append(want, fmt.Sprintf("%s %d false", tc.status, tc.value))
	}
	for i, got := range check.LeanRows("godiff-json-v2-unmarshal-decode", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d UnmarshalDecode cases passed\n", len(want))
}
