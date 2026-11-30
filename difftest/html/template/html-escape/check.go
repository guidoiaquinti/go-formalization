package main

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

var writeFailure = errors.New("fixture writer failure")

type writer struct {
	calls []string
	fail  bool
}

func (w *writer) Write(chunk []byte) (int, error) {
	w.calls = append(w.calls, string(chunk))
	if w.fail {
		return 0, writeFailure
	}
	return len(chunk), nil
}

var entities = map[byte]string{
	0: "\uFFFD", '"': "&#34;", '\'': "&#39;", '&': "&amp;", '<': "&lt;", '>': "&gt;",
}

var replacements = strings.NewReplacer(
	"\x00", "\uFFFD", "\"", "&#34;", "'", "&#39;", "&", "&amp;", "<", "&lt;", ">", "&gt;",
)

func escapeCalls(input string) []string {
	var trace []string
	for {
		special := strings.IndexAny(input, "\x00\"'&<>")
		if special < 0 {
			return append(trace, input)
		}
		trace = append(trace, input[:special], entities[input[special]])
		input = input[special+1:]
	}
}

func javascriptCalls(input string) []string {
	var trace []string
	last := 0
	escaped := map[rune]string{
		'\\': `\\`, '\'': `\'`, '"': `\"`, '<': `\u003C`, '>': `\u003E`,
		'&': `\u0026`, '=': `\u003D`,
	}
	for at, r := range input {
		if r >= 32 && r < utf8.RuneSelf && escaped[r] == "" {
			continue
		}
		trace = append(trace, input[last:at])
		_, width := utf8.DecodeRuneInString(input[at:])
		last = at + width
		switch {
		case escaped[r] != "":
			trace = append(trace, escaped[r])
		case r < 32:
			pair := fmt.Sprintf("%02X", r)
			trace = append(trace, "\\u00", pair[:1], pair[1:])
		case unicode.IsPrint(r):
			trace = append(trace, input[at:last])
		default:
			trace = append(trace, fmt.Sprintf("\\u%04X", r))
		}
	}
	return append(trace, input[last:])
}

func encodeBytes(dst *bytes.Buffer, data string) {
	for i := range len(data) {
		fmt.Fprintf(dst, " %d", data[i])
	}
}

func encodeResult(trace []string, output string) string {
	var row bytes.Buffer
	fmt.Fprint(&row, len(trace))
	for _, call := range trace {
		fmt.Fprintf(&row, " %d", len(call))
		encodeBytes(&row, call)
	}
	fmt.Fprintf(&row, " %d", len(output))
	encodeBytes(&row, output)
	return row.String()
}

func main() {
	cases := []string{"", "é", "\xff<&", "a\x00b", "\"'&<>\x00", "clean", "left<right", "=\x00\x1f", "A\u2028\u2029B", "é😀", "\xf0\x9f", "\U00100000"}
	for first := range 256 {
		for second := range 256 {
			cases = append(cases, string([]byte{byte(first), byte(second)}))
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			const alphabet = "ab\x00<>\xff\x80a\"'&\n"
			data := make([]byte, random.Intn(33))
			for i := range data {
				data[i] = alphabet[random.Intn(len(alphabet))]
			}
			cases = append(cases, string(data))
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		input.WriteByte('0')
		encodeBytes(&input, c)
		input.WriteByte('\n')
	}
	for i, lean := range check.LeanRows("godiff-html-template-html-escape", len(cases), &input) {
		c := cases[i]
		wantTrace := escapeCalls(c)
		wantOutput := replacements.Replace(c)
		jsTrace := javascriptCalls(c)
		jsOutput := strings.Join(jsTrace, "")
		for _, fail := range []bool{false, true} {
			w := writer{fail: fail}
			template.HTMLEscape(&w, []byte(c))
			if !slices.Equal(w.calls, wantTrace) {
				log.Fatalf("input %q, writer errors %t: got calls %q, want %q", c, fail, w.calls, wantTrace)
			}
			js := writer{fail: fail}
			template.JSEscape(&js, []byte(c))
			if !slices.Equal(js.calls, jsTrace) {
				log.Fatalf("input %q, writer errors %t: Go JS calls %q, want %q", c, fail, js.calls, jsTrace)
			}
		}
		if got := template.JSEscapeString(c); got != jsOutput {
			log.Fatalf("input %q: Go JS string %q, want %q", c, got, jsOutput)
		}
		if got := template.HTMLEscapeString(c); got != wantOutput {
			log.Fatalf("input %q: Go string %q, want %q", c, got, wantOutput)
		}
		if want := encodeResult(wantTrace, wantOutput) + "|" + encodeResult(jsTrace, jsOutput); lean != want {
			log.Fatalf("input %q: Lean got %q, want %q", c, lean, want)
		}
	}
	fmt.Printf("%d write traces and escaped strings agree, including failing writers and seeds 17, 2718, 65537\n", len(cases))
}
