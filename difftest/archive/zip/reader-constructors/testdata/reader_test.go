package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type goleanReaderConstructorFixture struct {
	Mode, Input, Secure, SizeMode, Status int
	Name, Comment, Want                   string
}

var goleanReadFailure = errors.New("fixture ReaderAt failure")

type goleanReaderAt struct {
	*bytes.Reader
	failed bool
	calls  int
}

func (r *goleanReaderAt) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	if r.failed {
		return 0, goleanReadFailure
	}
	return r.Reader.ReadAt(p, off)
}

func goleanZIPData(t *testing.T, c goleanReaderConstructorFixture) []byte {
	t.Helper()
	if c.Input == 1 {
		return []byte("not a zip file")
	}
	var body bytes.Buffer
	w := NewWriter(&body)
	if err := w.SetComment(c.Comment); err != nil {
		t.Fatal(err)
	}
	if _, err := w.CreateHeader(&FileHeader{Name: c.Name, Method: Store}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return body.Bytes()
}

func goleanInitStatus(t *testing.T, err error) int {
	t.Helper()
	switch {
	case err == nil:
		return 0
	case err == ErrInsecurePath:
		return 1
	case err == ErrFormat:
		return 2
	case err == goleanReadFailure:
		return 3
	case err.Error() == "zip: size cannot be negative":
		return 4
	case errors.Is(err, os.ErrNotExist):
		return 5
	default:
		t.Fatalf("unexpected constructor error: %v", err)
	}
	return -1
}

func goleanConfirmReader(t *testing.T, r *Reader, source io.ReaderAt, c goleanReaderConstructorFixture) {
	t.Helper()
	if r.r != source || r.Comment != c.Comment || len(r.File) != 1 || r.File[0].Name != c.Name || r.File[0].zip != r {
		t.Fatalf("incorrect initialized reader for %q / %q", c.Name, c.Comment)
	}
	raw, err := r.File[0].OpenRaw()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(raw); err != nil || len(got) != 0 {
		t.Fatalf("raw read %x, %v", got, err)
	}
}

func TestGoLeanReaderConstructors(t *testing.T) {
	fixtures, err := os.Open(os.Getenv("GOLEAN_ZIP_READER_CONSTRUCTORS"))
	if err != nil {
		t.Fatal(err)
	}
	defer fixtures.Close()
	decoder := gob.NewDecoder(fixtures)
	path := filepath.Join(t.TempDir(), "archive.zip")
	for row := 0; ; row++ {
		var c goleanReaderConstructorFixture
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		mode := "zipinsecurepath=1"
		if c.Secure != 0 {
			mode = "zipinsecurepath=0"
		}
		t.Setenv("GODEBUG", mode)
		got := ""
		switch c.Mode {
		case 0:
			raw := goleanZIPData(t, c)
			src := &goleanReaderAt{Reader: bytes.NewReader(raw), failed: c.Input == 2}
			size := int64(len(raw))
			switch c.SizeMode {
			case 1:
				size = -1
			case 2:
				size = 0
			case 3:
				size = -1 << 63
			}
			r, err := NewReader(src, size)
			if size < 0 && src.calls != 0 {
				t.Fatal("negative size reached ReaderAt")
			}
			if r != nil {
				goleanConfirmReader(t, r, src, c)
			}
			got = fmt.Sprintf("%t:%d", r != nil, goleanInitStatus(t, err))
		case 1:
			if c.Input == 2 {
				if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
					t.Fatal(err)
				}
			} else if err := os.WriteFile(path, goleanZIPData(t, c), 0600); err != nil {
				t.Fatal(err)
			}
			r, err := OpenReader(path)
			if r != nil {
				if r.f == nil || r.f.Name() != path {
					t.Fatal("unexpected file ownership")
				}
				goleanConfirmReader(t, &r.Reader, r.f, c)
				if err := r.Close(); err != nil {
					t.Fatal(err)
				}
			}
			got = fmt.Sprintf("%t:%d", r != nil, goleanInitStatus(t, err))
		case 2:
			r := &ReadCloser{}
			if c.Status != 2 {
				r.f, err = os.Create(path)
				if err != nil {
					t.Fatal(err)
				}
				defer r.f.Close()
				if c.Status == 1 {
					if err := r.f.Close(); err != nil {
						t.Fatal(err)
					}
				}
			}
			err := r.Close()
			switch {
			case err == nil:
				got = "0"
			case errors.Is(err, os.ErrClosed):
				var pathError *os.PathError
				if !errors.As(err, &pathError) || pathError.Path != path || pathError.Op != "close" {
					t.Fatalf("unexpected closed-file error: %v", err)
				}
				got = "1"
			case err == os.ErrInvalid:
				got = "2"
			default:
				t.Fatalf("unexpected close error: %v", err)
			}
			if r.f != nil {
				if _, err := r.f.Stat(); !errors.Is(err, os.ErrClosed) {
					t.Fatalf("file still usable: %v", err)
				}
			}
		}
		if got != c.Want {
			t.Fatalf("row %d: Go %q, Lean %q", row, got, c.Want)
		}
	}
}
