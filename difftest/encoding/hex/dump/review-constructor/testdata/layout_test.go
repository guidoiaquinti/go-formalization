package hex

import (
	"io"
	"strings"
	"testing"
)

type constructorWriter struct{ token int }

func (*constructorWriter) Write([]byte) (int, error) {
	panic("Dumper invoked the writer")
}

func TestGoLeanHexDumpReview(t *testing.T) {
	input := []byte("0123456789ABCDEF\x7f")
	want := "00000000  30 31 32 33 34 35 36 37  38 39 41 42 43 44 45 46  |0123456789ABCDEF|\n" +
		"00000010  7f" + strings.Repeat(" ", 48) + "|.|\n"
	if got := Dump(input); got != want {
		t.Fatalf("Dump = %q, want %q", got, want)
	}
	if Dump(nil) != "" || Dump([]byte{}) != "" || string(input) != "0123456789ABCDEF\x7f" {
		t.Fatal("Dump must preserve input and return no empty line for zero bytes")
	}

	var typedNil *constructorWriter
	for _, w := range []io.Writer{nil, typedNil, &constructorWriter{token: 42}} {
		a, aOK := Dumper(w).(*dumper)
		b, bOK := Dumper(w).(*dumper)
		if !aOK || !bOK || a == nil || b == nil || a == b {
			t.Fatal("Dumper must allocate a distinct concrete receiver on each call")
		}
		wantState := dumper{w: w}
		if *a != wantState || *b != wantState {
			t.Fatal("Dumper must retain the exact writer and initialize the remaining state to zero")
		}
		a.used = 1
		if *b != wantState {
			t.Fatal("mutating one dumper changed the other")
		}
	}
}
