package zlib

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/adler32"
	"io"
	"os"
	"strings"
	"testing"
)

var goLeanReaderStateError = errors.New("scripted zlib header error")

type goLeanReaderStateSource struct {
	*bytes.Reader
	terminal error
}

func (source goLeanReaderStateSource) Read(p []byte) (int, error) {
	n, err := source.Reader.Read(p)
	if err == io.EOF {
		err = source.terminal
	}
	return n, err
}

func TestGoLeanZlibReaderState(t *testing.T) {
	var rows strings.Builder
	const header = "\x78\x9c"
	active, err := NewReader(strings.NewReader(header))
	if err != nil {
		t.Fatal(err)
	}
	defer active.Close()
	reused := active.(*reader)
	inflater := reused.decompressor
	code := func(err error) int {
		switch err {
		case nil:
			return 0
		case io.ErrUnexpectedEOF:
			return 1
		case ErrHeader:
			return 2
		case ErrDictionary:
			return 3
		case goLeanReaderStateError:
			return 4
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(input, dict []byte, terminal int) {
		fmt.Fprintf(&rows, "%d %d", terminal, len(dict))
		for _, data := range [][]byte{dict, input} {
			for _, b := range data {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		rows.WriteByte('|')
		src := func() goLeanReaderStateSource {
			failure := io.EOF
			if terminal == 4 {
				failure = goLeanReaderStateError
			}
			return goLeanReaderStateSource{bytes.NewReader(input), failure}
		}
		render := func(z *reader, source goLeanReaderStateSource, err error) {
			failure := code(err)
			if z.r != source || z.err != err || (z.digest == nil) != (failure != 0) ||
				(z.digest != nil && z.digest.Sum32() != 1) {
				t.Fatalf("unexpected state on input %x: %v", input, err)
			}
			fmt.Fprintf(&rows, "%d %d %t %t", len(input)-source.Len(), failure, z.decompressor != nil, z.digest != nil)
			for _, b := range z.scratch {
				fmt.Fprintf(&rows, " %d", b)
			}
		}
		fresh := func(z io.ReadCloser, source goLeanReaderStateSource, err error) {
			if err != nil {
				if z != nil {
					t.Fatalf("returned a reader with error %v", err)
				}
				fmt.Fprintf(&rows, "err:%d", code(err))
				return
			}
			render(z.(*reader), source, err)
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
		}
		source := src()
		z, err := NewReader(source)
		fresh(z, source, err)
		rows.WriteString(" / ")
		source = src()
		z, err = NewReaderDict(source, dict)
		fresh(z, source, err)
		rows.WriteString(" / ")
		source = src()
		err = reused.Reset(source, dict)
		if reused.decompressor != inflater {
			t.Fatal("Reset replaced the active inflater")
		}
		render(reused, source, err)
		rows.WriteByte('\n')
	}
	for word := range 65536 {
		observe([]byte{byte(word >> 8), byte(word)}, nil, 1)
	}
	dict := []byte("preset dictionary")
	for i := range 256 {
		data := append([]byte{0x78, 0xbb}, make([]byte, i%5)...)
		if i%5 == 4 {
			binary.BigEndian.PutUint32(data[2:], adler32.Checksum(dict))
			if i%2 == 0 {
				data[5] ^= 1
			}
		}
		observe(data, dict, 1+3*(i%2))
	}
	for _, input := range [][]byte{nil, {0x78}, {0x78, 0xbb}, {0x78, 0xbb, 0x00}} {
		for _, terminal := range []int{1, 4} {
			observe(input, dict, terminal)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_ZLIB_READER_STATE_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
