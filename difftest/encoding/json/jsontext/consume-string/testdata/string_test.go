package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonwire"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type stringTerminalReader struct{}

func (stringTerminalReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

type stringByteReader struct{ *strings.Reader }

func (r stringByteReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.Reader.Read(p)
}

func stringIssue(err error) int {
	switch {
	case err == nil:
		return 0
	case err == io.ErrUnexpectedEOF:
		return 2
	case err == jsonwire.ErrInvalidUTF8:
		return 3
	case errors.Is(err, io.ErrClosedPipe):
		return 4
	default:
		return 1
	}
}

func TestGoLeanDecoderString(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECODER_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Data, Want   string
		Split        int
		Strict, Fail bool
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
		d.rd = stringByteReader{strings.NewReader(r.Data[r.Split:])}
		if r.Fail {
			d.rd = io.MultiReader(d.rd, stringTerminalReader{})
		}
		if !r.Strict {
			d.Flags.Set(jsonflags.AllowInvalidUTF8 | 1)
		}
		var flags, oracleFlags jsonwire.ValueFlags
		pos, err := d.consumeString(&flags, 2)
		n, oracleErr := jsonwire.ConsumeString(&oracleFlags, []byte(r.Data), r.Strict)
		code := stringIssue(oracleErr)
		if code == 2 && r.Fail {
			code = 4
		}
		got := fmt.Sprintf("%d %d %d", d.offsetAt(pos)-13, flags, stringIssue(err))
		oracle := fmt.Sprintf("%d %d %d", n, oracleFlags, code)
		if got != r.Want || got != oracle || d.previousOffsetEnd() != 12 {
			t.Fatalf("row %d input %q split %d strict=%v fail=%v: Go %q Lean %q contiguous %q (%v)", i, r.Data, r.Split, r.Strict, r.Fail, got, r.Want, oracle, err)
		}
	}
	t.Logf("%d string reads passed", len(rows))
}
