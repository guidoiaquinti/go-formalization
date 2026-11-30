package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"os"
	"testing"
)

var checksumReadErrors = []error{nil, io.EOF, io.ErrUnexpectedEOF, errors.New("checksum backend fixture"), ErrChecksum, ErrFormat}

type checksumReadProbe struct {
	data  []byte
	err   error
	calls int
}

func (s *checksumReadProbe) Read(dst []byte) (int, error) {
	s.calls++
	return copy(dst, s.data), s.err
}

func (*checksumReadProbe) Close() error { return nil }

type checksumHashProbe struct {
	hash.Hash32
	writes, sums int
	t            *testing.T
	want         []byte
}

func (h *checksumHashProbe) Write(data []byte) (int, error) {
	h.writes++
	if !bytes.Equal(data, h.want) {
		h.t.Fatalf("hash update got %x, want %x", data, h.want)
	}
	return h.Hash32.Write(data)
}

func (h *checksumHashProbe) Sum32() uint32 {
	h.sums++
	return h.Hash32.Sum32()
}

func checksumErrorCode(t *testing.T, err error) int {
	t.Helper()
	for i, want := range checksumReadErrors {
		if err == want {
			return i
		}
	}
	t.Fatalf("unexpected error identity %v", err)
	return -1
}

func TestGoLeanChecksumRead(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_CHECKSUM_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Position, Size uint64
			Sticky, Err    int
			CRC            uint32
			Prefix, Data   []byte
			HasDescriptor  bool
			Descriptor     []byte
			Want           string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned Go cases", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		backend := &checksumReadProbe{data: c.Data, err: checksumReadErrors[c.Err]}
		h := &checksumHashProbe{Hash32: crc32.NewIEEE(), t: t, want: c.Data}
		h.Hash32.Write(c.Prefix)
		desc := bytes.NewReader(c.Descriptor)
		r := &checksumReader{rc: backend, hash: h, nread: c.Position, err: checksumReadErrors[c.Sticky],
			f: &File{FileHeader: FileHeader{CRC32: c.CRC, UncompressedSize64: c.Size}}}
		if c.HasDescriptor {
			r.desr = desc
		}
		observe := func() string {
			startDesc := desc.Len()
			backend.calls, h.writes, h.sums = 0, 0, 0
			buf := bytes.Repeat([]byte{0xb5}, len(c.Data)+3)
			n, err := r.Read(buf)
			if backend.calls != 0 && !bytes.Equal(buf[:len(c.Data)], c.Data) {
				t.Fatalf("case %d: backend data lost: %x", i, buf)
			}
			untouched := buf[len(c.Data):]
			if backend.calls == 0 {
				untouched = buf
			}
			if !bytes.Equal(untouched, bytes.Repeat([]byte{0xb5}, len(untouched))) {
				t.Fatalf("case %d: buffer changed outside backend write", i)
			}
			return fmt.Sprintf("%d:%d:%d:%d:%d:%d:%d:%d", n, checksumErrorCode(t, err), r.nread,
				checksumErrorCode(t, r.err), backend.calls, h.writes, h.sums, startDesc-desc.Len())
		}
		first, second := observe(), observe()
		if got := first + "|" + second; got != c.Want {
			t.Fatalf("case %d %+v: Go %s, Lean %s", i, c, got, c.Want)
		}
	}
}
