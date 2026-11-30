package zip

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type openRawFixture struct {
	Header [30]byte
	Offset int64
	Size   int64
	Status string
	Start  int64
	Length int64
}

type openRawReader struct {
	t     *testing.T
	c     openRawFixture
	calls int
	err   error
}

func (r *openRawReader) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	if r.calls == 1 {
		if off != r.c.Offset || len(p) != len(r.c.Header) {
			r.t.Fatalf("unexpected header read: offset %d length %d", off, len(p))
		}
		if r.err != nil {
			return copy(p, r.c.Header[:4]), r.err
		}
		return copy(p, r.c.Header[:]), nil
	}
	if off != r.c.Start || int64(len(p)) != min(16, r.c.Length) {
		r.t.Fatalf("unexpected payload read: offset %d length %d", off, len(p))
	}
	for i := range p {
		p[i] = byte(i + 23)
	}
	return len(p), nil
}

func TestGoLeanOpenRaw(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_OPEN_RAW"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	injected := errors.New("test ReaderAt error")
	for i := 0; ; i++ {
		var c openRawFixture
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no test cases")
			}
			t.Logf("%d raw section cases agree with Go", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		reader := &openRawReader{t: t, c: c}
		var wantErr error
		switch c.Status {
		case "read":
			reader.err = injected
			wantErr = injected
		case "format":
			wantErr = ErrFormat
		}
		f := &File{zipr: reader, headerOffset: c.Offset, FileHeader: FileHeader{CompressedSize64: uint64(c.Size), UncompressedSize64: uint64(c.Size) + 1, Method: Deflate}}
		raw, err := f.OpenRaw()
		if reader.calls != 1 || err != wantErr {
			t.Fatalf("case %d: OpenRaw returned %v and made %d reads, want %v and one read", i, err, reader.calls, wantErr)
		}
		if wantErr != nil {
			if raw != nil {
				t.Fatalf("case %d: expected nil reader on error", i)
			}
			continue
		}
		sr, ok := raw.(*io.SectionReader)
		if !ok {
			t.Fatalf("case %d: got reader of type %T", i, raw)
		}
		underlying, off, size := sr.Outer()
		if underlying != reader || off != c.Start || size != c.Length || sr.Size() != c.Length {
			t.Fatalf("case %d: wrong section offset %d or length %d", i, off, size)
		}
		var p [16]byte
		n, err := raw.Read(p[:])
		if c.Length == 0 {
			if n != 0 || err != io.EOF || reader.calls != 1 {
				t.Fatalf("case %d: empty section read got %d, %v and %d calls", i, n, err, reader.calls)
			}
			continue
		}
		if int64(n) != min(16, c.Length) || err != nil || reader.calls != 2 {
			t.Fatalf("case %d: Read got %d, %v and %d calls", i, n, err, reader.calls)
		}
		for j, b := range p[:n] {
			if b != byte(j+23) {
				t.Fatalf("case %d: payload byte %d changed to %d", i, j, b)
			}
		}
	}
}
