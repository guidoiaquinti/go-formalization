package big

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanScanner struct {
	fmt.ScanState
	rune                   rune
	size, reads, unreads   int
	readError, unreadError error
}

func (s *goLeanScanner) ReadRune() (rune, int, error) {
	s.reads++
	return s.rune, s.size, s.readError
}
func (s *goLeanScanner) UnreadRune() error {
	s.unreads++
	return s.unreadError
}

func TestGoLeanByteReader(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_BYTE_READER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d := gob.NewDecoder(f)
	failures := []error{nil, io.EOF, errors.New("scanner error")}
	message := func(err error) string {
		if err == nil {
			return ""
		}
		return err.Error()
	}
	for row := 0; ; row++ {
		var c struct {
			Rune, Size, ReadError, UnreadError int
			Want                               string
		}
		if err := d.Decode(&c); err != nil {
			if err == io.EOF && row > 0 {
				t.Logf("%d pinned byte-reader observations", row)
				return
			}
			t.Fatal(err)
		}
		state := &goLeanScanner{rune: rune(c.Rune), size: c.Size, readError: failures[c.ReadError], unreadError: failures[c.UnreadError]}
		r := byteReader{state}
		b, read := r.ReadByte()
		if state.reads != 1 || state.unreads != 0 || state.readError != nil && read != state.readError {
			t.Fatalf("row %d: read did not forward exactly once", row)
		}
		unread := r.UnreadByte()
		if state.reads != 1 || state.unreads != 1 || unread != state.unreadError {
			t.Fatalf("row %d: unread did not preserve callback result", row)
		}
		if got := fmt.Sprintf("%d|%s|%s", b, message(read), message(unread)); got != c.Want {
			t.Fatalf("row %d %+v Go %q", row, c, got)
		}
	}
}
