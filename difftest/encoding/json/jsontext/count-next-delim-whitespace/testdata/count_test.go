package jsontext

import (
	"bytes"
	"strings"
	"testing"
)

func TestGoLeanCountNextDelimWhitespace(t *testing.T) {
	const trim = ",: \n\r\t"
	cases := 0
	check := func(input string, want int) {
		// The first token positions the decoder immediately before the test suffix.
		for _, preload := range []bool{false, true} {
			rd := bytes.NewBufferString("null" + input)
			dec := NewDecoder(rd)
			if preload {
				if _, err := dec.ReadToken(); err != nil {
					t.Fatal(err)
				}
			} else {
				rd.Reset()
				rd.WriteString(input)
			}
			offset := dec.InputOffset()
			if got := dec.s.CountNextDelimWhitespace(); got != want || dec.InputOffset() != offset {
				t.Fatalf("input %q preload=%v: count %d, expected %d; offset %d, expected %d", input, preload, got, want, dec.InputOffset(), offset)
			}
			cases++
		}
	}
	var visit func(string)
	visit = func(prefix string) {
		check(prefix, len(prefix))
		for b := range 256 {
			count := len(prefix)
			if strings.ContainsRune(trim, rune(b)) {
				count++
			}
			check(prefix+string([]byte{byte(b)})+"x", count)
		}
		if len(prefix) < 2 {
			for _, b := range trim {
				visit(prefix + string(b))
			}
		}
	}
	visit("")
	t.Logf("%d direct counts passed", cases)
}
