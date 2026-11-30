package jsontext

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type goLeanFetchReader struct {
	mode, calls int
}

func (r *goLeanFetchReader) Read(dst []byte) (int, error) {
	r.calls++
	switch {
	case r.mode == 0 && r.calls == 1:
		return 0, nil
	case r.mode == 0:
		return copy(dst, "z"), io.ErrClosedPipe
	case r.mode == 1:
		return 0, io.EOF
	default:
		return 0, io.ErrClosedPipe
	}
}

func TestGoLeanDecoderFetch(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECODER_FETCH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var fixtures []struct {
		Cap, Base, Start, End, Mode int
		Input, Expected             string
	}
	if err := gob.NewDecoder(f).Decode(&fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatal("missing fixtures")
	}
	for _, r := range fixtures {
		reader := &goLeanFetchReader{mode: r.Mode}
		var d decoderState
		d.rd = reader
		d.buf = append(make([]byte, 0, r.Cap), r.Input...)
		d.baseOffset = int64(r.Base)
		d.prevStart, d.prevEnd = r.Start, r.End
		err := d.fetch()
		status := "ok"
		switch {
		case err == io.ErrUnexpectedEOF:
			status = "unexpected-eof"
		case errors.Is(err, io.ErrClosedPipe):
			var wrapped *ioError
			if !errors.As(err, &wrapped) {
				t.Fatalf("expected wrapped reader error, got %v", err)
			}
			status = "pipe"
		case err != nil:
			t.Fatal(err)
		}
		got := strings.TrimSpace(fmt.Sprintf("%s %d %d %d %s",
			status, cap(d.buf), d.baseOffset, d.prevEnd, d.buf))
		wantCalls := 1
		if r.Mode == 0 {
			wantCalls = 2
		}
		if got != r.Expected || d.prevStart != 0 || reader.calls != wantCalls {
			t.Fatalf("fixture %+v: got %q, start %d, reads %d", r, got, d.prevStart, reader.calls)
		}
	}
}
