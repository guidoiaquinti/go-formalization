package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonwire"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

type goLeanValueRetryReader struct {
	reader *strings.Reader
	failed bool
}

func (r *goLeanValueRetryReader) Read(p []byte) (int, error) {
	if !r.failed {
		r.failed = true
		return 0, io.ErrClosedPipe
	}
	return r.reader.Read(p)
}

func TestGoLeanDecoderStateValue(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_DECODER_STATE_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var fixtures []struct {
		Input, Expected string
		Mode            int
	}
	if err := gob.NewDecoder(f).Decode(&fixtures); err != nil {
		t.Fatal(err)
	}
	if len(fixtures) == 0 {
		t.Fatal("missing fixtures")
	}
	for _, f := range fixtures {
		var reader io.Reader = strings.NewReader(f.Input)
		if f.Mode == 2 {
			reader = &goLeanValueRetryReader{reader: strings.NewReader(f.Input)}
		}
		d := &NewDecoder(reader).s
		if f.Mode != 0 {
			d.PeekKind()
			if (f.Mode == 1 && (d.peekPos <= 0 || d.peekErr != nil)) ||
				(f.Mode == 2 && (d.peekPos != -1 || !errors.Is(d.peekErr, io.ErrClosedPipe))) {
				t.Fatalf("fixture %+v: wrong cache: %d, %v", f, d.peekPos, d.peekErr)
			}
		}
		read := func() string {
			var flags jsonwire.ValueFlags
			raw, err := d.ReadValue(&flags)
			offset := d.previousOffsetEnd()
			if err == nil {
				return fmt.Sprintf("%s@%d", raw, offset)
			}
			if raw != nil {
				t.Fatalf("fixture %+v: returned bytes on error: %q", f, raw)
			}
			if errors.Is(err, io.ErrClosedPipe) {
				return fmt.Sprintf("io@%d", offset)
			}
			var syntax *SyntacticError
			if errors.As(err, &syntax) {
				return fmt.Sprintf("syntax@%d", offset)
			}
			t.Fatalf("fixture %+v: %v", f, err)
			return ""
		}
		got := read()
		if d.peekPos != 0 || d.peekErr != nil {
			t.Fatalf("fixture %+v: stale cache", f)
		}
		got += " cold"
		if f.Mode == 2 {
			got += " " + read()
		}
		if got != f.Expected {
			t.Fatalf("fixture %+v: got %q", f, got)
		}
	}
}
