package jsontext

import (
	"bufio"
	"encoding/gob"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPointer(t *testing.T) {
	testGoLeanPointer(t, 61920)
}

func testGoLeanPointer(t *testing.T, expectedRows int) {
	t.Helper()
	f, err := os.Open(os.Getenv("GOLEAN_JSONTEXT_POINTER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	octets := func(s string) string {
		cells := make([]string, len(s))
		for i, b := range []byte(s) {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	bit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	render := func(s []string) string {
		fields := make([]string, len(s))
		for i, tok := range s {
			fields[i] = octets(tok)
		}
		return strconv.Itoa(len(s)) + ":" + strings.Join(fields, ";")
	}
	for n := 0; ; n++ {
		var r struct {
			Pointer, Child, Token, Want string
			Stop, SecondStop            int
		}
		if err := dec.Decode(&r); err == io.EOF && n == expectedRows {
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		p := Pointer(r.Pointer)
		var full []string
		for tok := range p.Tokens() {
			full = append(full, tok)
		}
		iterator := p.Tokens()
		invoke := func(limit int) (out []string) {
			if limit != 0 {
				iterator(func(tok string) bool {
					out = append(out, tok)
					return limit < 0 || len(out) < limit
				})
			}
			return out
		}
		first, second := invoke(r.Stop), invoke(r.SecondStop)
		third, fourth := invoke(-1), invoke(-1)

		got := strings.Join([]string{bit(p.IsValid()), bit(p.Contains(Pointer(r.Child))), octets(string(p.Parent())), octets(p.LastToken()),
			octets(string(p.AppendToken(r.Token))), render(full), render(first), octets(unescapePointerToken(r.Token)), octets(string(appendEscapePointerName([]byte(r.Child), []byte(r.Token)))), render(second), render(third), render(fourth)}, "|")
		if got != r.Want {
			t.Fatalf("row %d pointer %q token %q: Go %q, Lean %q", n, p, r.Token, got, r.Want)
		}
	}
}
