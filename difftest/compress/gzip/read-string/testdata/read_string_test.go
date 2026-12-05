package gzip

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

var goLeanStringError = errors.New("scripted string reader error")

type goLeanStringSource struct {
	*bytes.Reader
	terminal error
}

func (source goLeanStringSource) ReadByte() (byte, error) {
	b, err := source.Reader.ReadByte()
	if err == io.EOF {
		err = source.terminal
	}
	return b, err
}

func TestGoLeanGzipReadString(t *testing.T) {
	var rows strings.Builder
	errs := []error{nil, io.EOF, io.ErrUnexpectedEOF, ErrHeader, goLeanStringError}
	code := func(err error) int {
		for i, candidate := range errs {
			if err == candidate {
				return i
			}
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	observe := func(initial uint32, terminal int, data []byte) {
		source := goLeanStringSource{bytes.NewReader(data), errs[terminal]}
		z := Reader{r: source, digest: initial}
		for i := range z.buf {
			z.buf[i] = 165
		}
		text, err := z.readString()
		consumed := len(data) - source.Len()
		limit := min(len(data), len(z.buf))
		terminator := bytes.IndexByte(data[:limit], 0)
		var wantText strings.Builder
		wantDigest := initial
		writeCount := limit
		if terminator >= 0 {
			for _, b := range data[:terminator] {
				wantText.WriteRune(rune(b))
			}
			writeCount = terminator + 1
			wantDigest = crc32.Update(initial, crc32.IEEETable, data[:writeCount])
			if err != nil {
				t.Fatalf("NUL at %d: unexpected error %v", terminator, err)
			}
		} else if limit == len(z.buf) {
			if err != ErrHeader {
				t.Fatalf("full buffer: expected ErrHeader, got %v", err)
			}
		} else {
			if err != errs[terminal] || z.buf[limit] != 0 {
				t.Fatalf("short input: error=%v buffer[%d]=%d", err, limit, z.buf[limit])
			}
		}
		if text != wantText.String() || z.digest != wantDigest || consumed != writeCount ||
			!bytes.Equal(z.buf[:writeCount], data[:writeCount]) {
			t.Fatalf("input length %d: got string %q CRC %#x consumed %d", len(data), text, z.digest, consumed)
		}
		stored := writeCount
		if terminator < 0 && limit < len(z.buf) {
			stored++
		}
		for _, b := range z.buf[stored:] {
			if b != 165 {
				t.Fatal("unwritten suffix changed")
			}
		}
		wantError := err
		if err == io.EOF {
			wantError = io.ErrUnexpectedEOF
		}
		normalized := noEOF(err)
		if normalized != wantError {
			t.Fatalf("noEOF(%v)=%v, want %v", err, normalized, wantError)
		}
		fmt.Fprintf(&rows, "%d %d", initial, terminal)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		fmt.Fprintf(&rows, "|%d %d %d %d ", code(err), code(normalized), consumed, z.digest)
		for i, r := range []rune(text) {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, r)
		}
		rows.WriteString(" / ")
		for i, b := range z.buf[:stored] {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
		rows.WriteByte('\n')
	}
	for i, data := range [][]byte{nil, {0}, {0x80, 0xff, 0}, {'A', 0, 'B'}, []byte("unterminated"), {0xff, 0xfe},
		bytes.Repeat([]byte{0xff}, 511), bytes.Repeat([]byte{0xff}, 512), bytes.Repeat([]byte{0xff}, 513),
		append(bytes.Repeat([]byte{0xff}, 510), 0), append(bytes.Repeat([]byte{0xff}, 511), 0), append(bytes.Repeat([]byte{0xff}, 512), 0)} {
		for _, terminal := range []int{1, 4} {
			observe(uint32(i)*0xffff, terminal, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			data := make([]byte, j%33)
			for i := range data {
				data[i] = byte(random.Uint32())
			}
			if j%2 == 0 {
				data = append(data, 0)
			}
			observe(random.Uint32(), 1+3*(j%2), data)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_READ_STRING_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
