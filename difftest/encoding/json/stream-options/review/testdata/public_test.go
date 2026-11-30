package json

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestGoLeanJSONStreamOptionsIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanJSONStreamOptions)
	t.Run("decodedOptions", func(t *testing.T) {
		dec := NewDecoder(strings.NewReader("9007199254740993 {\"extra\":1}"))
		dec.UseNumber()
		dec.UseNumber()
		var n any
		if err := dec.Decode(&n); err != nil || n != Number("9007199254740993") {
			t.Fatalf("decoded number %v (%T), error %v", n, n, err)
		}
		dec.DisallowUnknownFields()
		dec.DisallowUnknownFields()
		var dst struct{}
		if err := dec.Decode(&dst); err == nil || err.Error() != "json: unknown field \"extra\"" {
			t.Fatalf("decoded unknown field with error %v", err)
		}
	})
	t.Run("encodedOptions", func(t *testing.T) {
		var out bytes.Buffer
		enc := NewEncoder(&out)
		if err := enc.Encode("<&>"); err != nil || out.String() != "\"\\u003c\\u0026\\u003e\"\n" {
			t.Fatalf("default encoding %q, error %v", out.String(), err)
		}
		out.Reset()
		enc.SetEscapeHTML(false)
		enc.SetIndent("p", "\t")
		input := []string{"<&>"}
		if err := enc.Encode(input); err != nil || out.String() != "[\np\t\"<&>\"\np]\n" {
			t.Fatalf("configured encoding %q, error %v", out.String(), err)
		}
	})
	t.Run("bufferAtLaterOffset", func(t *testing.T) {
		dec := NewDecoder(bytes.NewBufferString("[12345 \t,"))
		if tok, err := dec.Token(); err != nil || tok != Delim('[') {
			t.Fatalf("first token %v, error %v", tok, err)
		}
		if tok, err := dec.Token(); err != nil || tok != float64(12345) {
			t.Fatalf("second token %v, error %v", tok, err)
		}
		if offset := dec.InputOffset(); offset != 6 {
			t.Fatalf("unadjusted offset %d", offset)
		}
		a, b := dec.Buffered(), dec.Buffered()
		first, errA := io.ReadAll(a)
		second, errB := io.ReadAll(b)
		if string(first) != " \t," || string(second) != " \t," || errA != nil || errB != nil {
			t.Fatalf("buffer readers returned %q, %q, errors %v and %v", first, second, errA, errB)
		}
		dec.hadPeeked = true
		if offset := dec.InputOffset(); offset != 8 {
			t.Fatalf("peek offset %d", offset)
		}
		dec.hadEOF = true
		if offset := dec.InputOffset(); offset != 9 {
			t.Fatalf("EOF offset %d", offset)
		}
	})
}
