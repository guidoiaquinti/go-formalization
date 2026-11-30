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
	var input bytes.Buffer
	var want []string
	for _, tc := range []struct {
		source        string
		start         bool
		kind, failure int
		more          bool
		status        string
	}{
		{"", false, 0, 1, false, "eof"},
		{" \n", false, 0, 1, false, "eof"},
		{"[]", true, ']', 0, false, "token"},
		{"{}", true, '}', 0, false, "token"},
		{"[1]", true, '0', 0, true, "token"},
		{`{"x":1}`, true, '"', 0, true, "token"},
		{"null", false, 'n', 0, true, "token"},
		{"!", false, 0, 2, true, "syntax"},
	} {
		d := json.NewDecoder(strings.NewReader(tc.source))
		if tc.start {
			if _, err := d.Token(); err != nil {
				log.Fatal(err)
			}
		}
		first, again := d.More(), d.More()
		token, err := d.Token()
		status := "token"
		var syntax *json.SyntaxError
		switch {
		case errors.Is(err, io.EOF):
			status = "eof"
		case errors.As(err, &syntax):
			status = "syntax"
		case err != nil:
			log.Fatalf("source %q: unexpected error %v", tc.source, err)
		}
		expected := fmt.Sprintf("%t %t %s", tc.more, tc.more, tc.status)
		if got := fmt.Sprintf("%t %t %s", first, again, status); got != expected {
			log.Fatalf("source %q: Go %q, want %q", tc.source, got, expected)
		}
		expectedToken := map[string]json.Token{
			"[]": json.Delim(']'), "{}": json.Delim('}'), "[1]": float64(1),
			`{"x":1}`: "x", "null": nil,
		}
		if value, ok := expectedToken[tc.source]; ok && token != value {
			log.Fatalf("source %q: token %v, want %v", tc.source, token, value)
		}
		fmt.Fprintln(&input, tc.kind, tc.failure)
		want = append(want, expected)
	}
	for i, got := range check.LeanRows("godiff-json-decoder-more", len(want), &input) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d Decoder.More sequences passed\n", len(want))
}
