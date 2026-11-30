package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func decode(d *json.Decoder) (string, error) {
	var n int
	err := d.Decode(&n)
	var syntax *json.SyntaxError
	var mismatch *json.UnmarshalTypeError
	switch {
	case err == nil:
		return strconv.Itoa(n), nil
	case err == io.EOF:
		return "eof", err
	case err == io.ErrUnexpectedEOF:
		return "unexpected EOF", err
	case errors.As(err, &syntax):
		return "syntax", err
	case errors.As(err, &mismatch):
		return "type", err
	default:
		log.Fatal(err)
		return "", err
	}
}

func main() {
	var input bytes.Buffer
	var want []string
	for mode, tc := range []struct {
		source, expected   string
		peek, more, sticky bool
	}{
		{"", "eof|eof", false, false, true},
		{"!", "syntax|syntax", false, false, true},
		{"[", "unexpected EOF|unexpected EOF", false, false, true},
		{`"x" 2`, "type|2", false, false, false},
		{" ", "eof|eof", true, false, true},
		{"!", "syntax|syntax", true, true, true},
		{"1 2", "1|2", true, true, false},
	} {
		d := json.NewDecoder(strings.NewReader(tc.source))
		if tc.peek && d.More() != tc.more {
			log.Fatalf("source %q: wrong More result", tc.source)
		}
		first, firstErr := decode(d)
		second, secondErr := decode(d)
		if first+"|"+second != tc.expected || (tc.sticky && firstErr != secondErr) {
			log.Fatalf("source %q: outcomes %q %q with errors %v and %v, want %q",
				tc.source, first, second, firstErr, secondErr, tc.expected)
		}
		fmt.Fprintln(&input, mode)
		want = append(want, tc.expected)
	}
	for i, got := range check.LeanRows("godiff-json-decoder-decode", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Decoder.Decode sequences passed\n", len(want))
}
