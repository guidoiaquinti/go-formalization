package jsontext

import (
	"errors"
	"strings"
	"testing"
)

func TestGoLeanCheckDelimiters(t *testing.T) {
	cases := []struct {
		prefix   string
		tokens   int
		delim    byte
		location string
	}{
		{"", 0, 0, "at start of value"},
		{"0", 1, 0, "at start of value"},
		{"[", 1, 0, "at start of value"},
		{"[0", 2, ',', "after array element (expecting ',' or ']')"},
		{"{", 1, 0, "at start of value"},
		{`{"n"`, 2, ':', "after object name (expecting ':')"},
		{`{"n":0`, 3, ',', "after object value (expecting ',' or '}')"},
	}
	sentinel := errors.New("reader failure")
	for _, c := range cases {
		for _, delim := range []byte{0, ',', ':'} {
			for next := range 256 {
				dec := NewDecoder(strings.NewReader(c.prefix + " "))
				for range c.tokens {
					if _, err := dec.ReadToken(); err != nil {
						t.Fatal(err)
					}
				}
				d := &dec.s
				d.Names.copyQuotedBuffer(d.buf)
				ws := next % 5
				d.buf = []byte("0x" + " \t\r\n"[:ws] + "x")
				d.prevStart, d.prevEnd, d.baseOffset = 1, 2, 11
				expected, location := c.delim, c.location
				if expected == ',' && (next == ']' || next == '}') {
					expected, location = 0, "at start of value"
				}
				verify := func(err error, want byte, loc string, success error) {
					t.Helper()
					if delim == want {
						if err != success {
							t.Fatalf("prefix %q next %d delimiter %q: got %v, expected %v", c.prefix, next, delim, err, success)
						}
						return
					}
					var syntax *SyntacticError
					if !errors.As(err, &syntax) || syntax.ByteOffset != int64(13+ws) || !strings.Contains(err.Error(), loc) {
						t.Fatalf("prefix %q next %d delimiter %q: %v, expected offset %d and %q", c.prefix, next, delim, err, 13+ws, loc)
					}
				}
				verify(d.checkDelim(delim, Kind(next)), expected, location, nil)
				verify(d.checkDelimBeforeIOError(delim, sentinel), c.delim, c.location, sentinel)
			}
		}
	}
	t.Log("5376 cases per delimiter method passed")
}
