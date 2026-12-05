package xml

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestGoLeanDecoderByteReview(t *testing.T) {
	d := &Decoder{r: strings.NewReader("a\nz"), saved: new(bytes.Buffer), nextByte: -1, line: 1}
	for _, want := range []byte{'a', '\n'} {
		if got, ok := d.getc(); !ok || got != want {
			t.Fatalf("getc = (%q, %t), want (%q, true)", got, ok, want)
		}
	}
	if d.line != 2 || d.linestart != 2 || d.offset != 2 || d.saved.String() != "a\n" {
		t.Fatalf("newline state: %+v", d)
	}
	d.ungetc('\n')
	if d.line != 1 || d.linestart != 2 || d.offset != 1 || d.nextByte != int('\n') {
		t.Fatalf("ungetc newline state: %+v", d)
	}
	if got, ok := d.getc(); !ok || got != '\n' || d.nextByte != -1 ||
		d.saved.String() != "a\n" || d.line != 2 || d.offset != 2 {
		t.Fatalf("pending newline replay: (%q, %t), state %+v", got, ok, d)
	}
	if got, ok := d.getc(); !ok || got != 'z' || d.saved.String() != "a\nz" {
		t.Fatalf("fresh byte after replay: (%q, %t), state %+v", got, ok, d)
	}
	if got, ok := d.getc(); ok || got != 0 || d.err != io.EOF || d.offset != 3 {
		t.Fatalf("EOF: (%q, %t), state %+v", got, ok, d)
	}
	d.ungetc('x')
	if got, ok := d.getc(); ok || got != 0 || d.nextByte != int('x') || d.offset != 2 {
		t.Fatalf("stored error should block the pending byte: (%q, %t), state %+v", got, ok, d)
	}
}
