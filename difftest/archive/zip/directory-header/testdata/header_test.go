package zip

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanDirectoryHeader(t *testing.T) {
	fixture, err := os.Open(os.Getenv("GOLEAN_ZIP_DIRECTORY_HEADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.Close()
	dec := gob.NewDecoder(bufio.NewReader(fixture))
	octets := func(raw []byte) string {
		cells := make([]string, len(raw))
		for i, b := range raw {
			cells[i] = strconv.Itoa(int(b))
		}
		return strings.Join(cells, ",")
	}
	for row := 0; ; row++ {
		var c struct {
			Data []byte
			Want string
		}
		if err := dec.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var f File
		err := readDirectoryHeader(&f, bytes.NewReader(c.Data))
		code := 0
		switch err {
		case nil:
		case io.EOF:
			code = 1
		case io.ErrUnexpectedEOF:
			code = 2
		case ErrFormat:
			code = 3
		default:
			t.Fatal(err)
		}
		_, offset := f.Modified.Zone()
		got := fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%d:%t:%d:%d:%d:%t|%s|%s|%s",
			code, f.CreatorVersion, f.ReaderVersion, f.Flags, f.Method, f.ModifiedTime, f.ModifiedDate, f.CRC32,
			f.CompressedSize, f.UncompressedSize, f.CompressedSize64, f.UncompressedSize64, f.ExternalAttrs,
			f.headerOffset, f.NonUTF8, f.Modified.Unix(), f.Modified.Nanosecond(), offset, f.Modified.Location() == time.UTC,
			octets([]byte(f.Name)), octets(f.Extra), octets([]byte(f.Comment)))
		if got != c.Want {
			t.Fatalf("row %d, data %x: Go %q, Lean %q", row, c.Data, got, c.Want)
		}
	}
}
