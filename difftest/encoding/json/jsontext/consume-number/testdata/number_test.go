package jsontext

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type numberTerminalReader struct{}

func (numberTerminalReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

type byteReader struct{ *strings.Reader }

func (r byteReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.Reader.Read(p)
}

func TestGoLeanDecoderNumber(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECODER_NUMBER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Data                    string
		Split, Matched, Outcome int
		Fail                    bool
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("missing fixtures")
	}
	for i, r := range rows {
		var d decoderState
		d.buf = append([]byte{'0', 'x'}, r.Data[:r.Split]...)
		d.baseOffset = 11
		d.prevEnd = 1
		d.rd = byteReader{strings.NewReader(r.Data[r.Split:])}
		if r.Fail {
			d.rd = io.MultiReader(d.rd, numberTerminalReader{})
		}
		pos, err := d.consumeNumber(2)
		code := 0
		switch {
		case err == io.ErrUnexpectedEOF:
			code = 2
		case errors.Is(err, io.ErrClosedPipe):
			code = 3
		case err != nil:
			code = 1
		}
		if code != r.Outcome || d.offsetAt(pos) != int64(13+r.Matched) || d.previousOffsetEnd() != 12 {
			t.Fatalf("row %d fixture %+v: offset=%d error=%v previous=%d", i, r, d.offsetAt(pos), err, d.previousOffsetEnd())
		}
	}
	t.Logf("%d number reads passed", len(rows))
}
