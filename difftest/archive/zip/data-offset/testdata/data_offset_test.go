package zip

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

type dataOffsetFixture struct {
	Header [30]byte
	Offset int64
	Status string
	Want   int64
	Body   int64
}

type dataOffsetReader struct {
	t       *testing.T
	fixture dataOffsetFixture
	calls   int
	readErr error
}

func (r *dataOffsetReader) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	if len(p) != len(r.fixture.Header) || off != r.fixture.Offset {
		r.t.Fatalf("ReadAt got length %d and offset %d, want %d and %d", len(p), off, len(r.fixture.Header), r.fixture.Offset)
	}
	if r.readErr != nil {
		return copy(p, r.fixture.Header[:4]), r.readErr
	}
	return copy(p, r.fixture.Header[:]), nil
}

func TestGoLeanDataOffset(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_DATA_OFFSET"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	readErr := errors.New("test ReaderAt error")
	for i := 0; ; i++ {
		var c dataOffsetFixture
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no test cases")
			}
			t.Logf("%d ZIP local headers agree with Go for DataOffset and findBodyOffset", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		r := &dataOffsetReader{t: t, fixture: c}
		var wantErr error
		switch c.Status {
		case "read":
			r.readErr = readErr
			wantErr = readErr
		case "format":
			wantErr = ErrFormat
		}
		f := &File{zipr: r, headerOffset: c.Offset}
		got, err := f.DataOffset()
		if got != c.Want || err != wantErr || r.calls != 1 {
			t.Fatalf("case %d: got offset %d, error %v, %d reads; want %d, %v, 1 read", i, got, err, r.calls, c.Want, wantErr)
		}
		r.calls = 0
		body, err := f.findBodyOffset()
		if body != c.Body || err != wantErr || r.calls != 1 {
			t.Fatalf("case %d: findBodyOffset got offset %d, error %v, %d reads; want %d, %v, 1 read", i, body, err, r.calls, c.Body, wantErr)
		}
	}
}
