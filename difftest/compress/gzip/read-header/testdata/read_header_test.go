package gzip

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
)

func TestGoLeanGzipReadHeader(t *testing.T) {
	var rows strings.Builder
	inflater := flate.NewReader(bytes.NewReader(nil))
	defer inflater.Close()
	code := func(err error) int {
		switch err {
		case nil:
			return 0
		case io.EOF:
			return 1
		case io.ErrUnexpectedEOF:
			return 2
		case ErrHeader:
			return 3
		}
		t.Fatalf("unexpected error %v", err)
		return -1
	}
	renderBytes := func(data []byte) {
		for i, b := range data {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, b)
		}
	}
	renderRunes := func(text string) {
		for i, r := range []rune(text) {
			if i != 0 {
				rows.WriteByte(',')
			}
			fmt.Fprint(&rows, r)
		}
	}
	observe := func(flag bool, data []byte) {
		mode := 0
		if flag {
			mode = 1
		}
		fmt.Fprint(&rows, mode)
		for _, b := range data {
			fmt.Fprintf(&rows, " %d", b)
		}
		rows.WriteByte('|')
		render := func(z *Reader, header Header, source *bytes.Reader, err error) {
			var timestamp int64
			if !header.ModTime.IsZero() {
				timestamp = header.ModTime.Unix()
			}
			fmt.Fprintf(&rows, "%d:%d:%d:%t:%d:%d:", code(err), len(data)-source.Len(), z.digest, z.decompressor != nil, header.OS, timestamp)
			if header.Extra == nil {
				rows.WriteByte('-')
			} else {
				renderBytes(header.Extra)
			}
			rows.WriteByte(':')
			renderRunes(header.Name)
			rows.WriteByte(':')
			renderRunes(header.Comment)
		}
		source := bytes.NewReader(data)
		direct := Reader{r: source, decompressor: inflater}
		hdr, err := direct.readHeader()
		if direct.err != nil || direct.decompressor != inflater {
			t.Fatal("readHeader changed stored error or inflater identity")
		}
		render(&direct, hdr, source, err)
		rows.WriteString(" / ")
		source = bytes.NewReader(data)
		fresh, err := NewReader(source)
		if err != nil {
			if fresh != nil {
				t.Fatalf("NewReader returned reader with error %v", err)
			}
			fmt.Fprintf(&rows, "err:%d", code(err))
		} else {
			render(fresh, fresh.Header, source, nil)
			fmt.Fprintf(&rows, ":%t", fresh.multistream)
			if err := fresh.Close(); err != nil {
				t.Fatal(err)
			}
		}
		rows.WriteString(" / ")
		source = bytes.NewReader(data)
		reset := Reader{decompressor: inflater, digest: 123, size: 456, Header: Header{Name: "old"}}
		err = reset.Reset(source)
		if reset.r != source || reset.err != err || reset.size != 0 || reset.decompressor != inflater {
			t.Fatalf("Reset did not replace state, err=%v", err)
		}
		render(&reset, reset.Header, source, err)
		fmt.Fprintf(&rows, ":%t", reset.multistream)
		reset.Multistream(flag)
		fmt.Fprintf(&rows, ":%t\n", reset.multistream)
	}
	for i := range 128 {
		flags := byte(i % 32)
		header := []byte{31, 139, 8, flags, 1, 2, 3, 4, 0, 255}
		if flags&4 != 0 {
			header = append(header, 2, 0, 0x80, 0xff)
		}
		if flags&8 != 0 {
			header = append(header, 'X', 0xff, 0)
		}
		if flags&16 != 0 {
			header = append(header, 'Y', 0x80, 0)
		}
		if flags&2 != 0 {
			header = binary.LittleEndian.AppendUint16(header, uint16(crc32.ChecksumIEEE(header)))
		}
		switch i / 32 {
		case 1:
			header = header[:i%len(header)]
		case 2:
			header[len(header)-1] ^= 1
		case 3:
			header = append(header, 0x77)
		}
		observe(i%2 == 0, header)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for j := range 17000 {
			header := make([]byte, j%38)
			for i := range header {
				header[i] = byte(random.Uint32())
			}
			if j%3 != 0 && len(header) >= 4 {
				copy(header, []byte{31, 139, 8, byte(j % 32)})
				// Exercise all optional fields without allocating an inflater
				// on every sampled case.
				header[3] |= 2
			}
			observe(j%2 == 0, header)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GZIP_READ_HEADER_ROWS"), []byte(rows.String()), 0600); err != nil {
		t.Fatal(err)
	}
}
