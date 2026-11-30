package jsonwire

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSONWireDiagnostics(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONWIRE_DIAGNOSTICS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	octets := func(s string) string {
		cells := make([]string, len(s))
		for i, b := range []byte(s) {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	format := func(e *InvalidTextError) string {
		return strings.Join([]string{octets(e.Label), octets(e.What), octets(e.Where)}, ":")
	}
	for row := 0; ; row++ {
		var c struct{ Data, Location, Label, Literal, Tail, Prefix, Want string }
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		b := []byte(c.Data)
		char := NewInvalidCharacterError(b, c.Location).(*InvalidTextError)
		escape := NewInvalidEscapeSequenceError(b).(*InvalidTextError)
		if *NewInvalidCharacterError(c.Data, c.Location).(*InvalidTextError) != *char ||
			*NewInvalidEscapeSequenceError(c.Data).(*InvalidTextError) != *escape {
			t.Fatal("generic string and bytes constructors disagree")
		}
		n, err := ConsumeLiteral(b, c.Literal)
		message := ""
		if err != nil {
			if err != io.ErrUnexpectedEOF {
				if _, ok := err.(*InvalidTextError); !ok {
					t.Fatalf("unexpected literal error type %T", err)
				}
			}
			message = err.Error()
		}
		raw := []byte(c.Tail)
		trim := TrimSuffixString(raw)
		if string(trim) != c.Prefix || len(trim) > 0 && &trim[0] != &raw[0] || cap(trim) != cap(raw) {
			t.Fatal("trimming stopped at the wrong quote or copied the prefix")
		}
		got := fmt.Sprintf("%s|%s|%s|%s|%d:%s|%s", octets(QuoteRune(b)), format(char), format(escape),
			octets((&InvalidTextError{Label: c.Label, What: c.Data, Where: c.Location}).Error()), n, octets(message), octets(string(trim)))
		if got != c.Want {
			t.Fatalf("row %d input %q: Go %q, Lean %q", row, c.Data, got, c.Want)
		}
	}
}
