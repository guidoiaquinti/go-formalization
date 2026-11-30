package zip

import (
	"encoding/gob"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"testing"
)

type fileOpenFixture struct {
	Header                           [30]byte
	Offset, Compressed, Uncompressed int64
	Name, Status, Want               string
	Flags                            uint16
	Profile                          int
}

type fileOpenSource struct {
	t     *testing.T
	c     fileOpenFixture
	calls int
	err   error
}

func (r *fileOpenSource) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	if r.calls != 1 || off != r.c.Offset || len(p) != len(r.c.Header) {
		r.t.Fatalf("unexpected setup read at %d of %d bytes after %d calls", off, len(p), r.calls)
	}
	if r.c.Status == "read" {
		return copy(p, r.c.Header[:4]), r.err
	}
	return copy(p, r.c.Header[:]), nil
}

type fileOpenCallback struct {
	io.Reader
	tag int
}

func (*fileOpenCallback) Close() error { return nil }

func newFileOpenCallback(tag int, calls *int) Decompressor {
	return func(r io.Reader) io.ReadCloser {
		*calls = *calls + 1
		return &fileOpenCallback{Reader: r, tag: tag}
	}
}

func TestGoLeanFileOpen(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_ZIP_FILE_OPEN"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	const localAndGlobal, globalOnly, absent = 65000, 65001, 65002
	var callbackCalls int
	RegisterDecompressor(localAndGlobal, newFileOpenCallback(2, &callbackCalls))
	RegisterDecompressor(globalOnly, newFileOpenCallback(2, &callbackCalls))
	t.Cleanup(func() {
		decompressors.Delete(uint16(localAndGlobal))
		decompressors.Delete(uint16(globalOnly))
	})
	injected := errors.New("test ReaderAt error")
	dec := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c fileOpenFixture
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no test cases")
			}
			t.Logf("%d reader setups agree with Go", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var z Reader
		method := uint16(absent)
		if c.Profile == 1 {
			method = localAndGlobal
			z.RegisterDecompressor(method, newFileOpenCallback(1, &callbackCalls))
		} else if c.Profile == 2 {
			method = globalOnly
		}
		src := &fileOpenSource{t: t, c: c, err: injected}
		f := File{FileHeader: FileHeader{Name: c.Name, Flags: c.Flags, Method: method,
			CompressedSize64: uint64(c.Compressed), UncompressedSize64: uint64(c.Uncompressed)},
			zip: &z, zipr: src, headerOffset: c.Offset}
		callbackCalls = 0
		opened, err := f.Open()
		got := observeFileOpen(t, opened, err, injected, &f, src)
		wantCalls := 0
		if _, ok := opened.(*checksumReader); ok {
			wantCalls = 1
		}
		if callbackCalls != wantCalls {
			t.Fatalf("case %d: got %d callback calls, want %d", i, callbackCalls, wantCalls)
		}
		if got != c.Want || src.calls != 1 {
			t.Fatalf("case %d: got %q and %d header calls, want %q and one call", i, got, src.calls, c.Want)
		}
	}
}

func observeFileOpen(t *testing.T, r io.ReadCloser, err, injected error, f *File, src *fileOpenSource) string {
	t.Helper()
	if err != nil {
		if r != nil {
			t.Fatal("Open returned a reader and an error")
		}
		switch err {
		case injected:
			return "read"
		case ErrFormat:
			return "format"
		case ErrAlgorithm:
			return "algorithm"
		default:
			t.Fatalf("unexpected Open error: %v", err)
		}
	}
	switch r := r.(type) {
	case *dirReader:
		var p [1]byte
		n, err := r.Read(p[:])
		if n != 0 || r.Close() != nil {
			t.Fatal("directory reader returned data or failed to close")
		}
		if err == io.EOF {
			return "directory eof"
		}
		if err == ErrFormat {
			return "directory format"
		}
		t.Fatalf("unexpected directory error: %v", err)
	case *checksumReader:
		callback, ok := r.rc.(*fileOpenCallback)
		if !ok || r.f != f || r.nread != 0 || r.err != nil || r.hash.Sum32() != 0 {
			t.Fatal("incorrect initial checksum reader state")
		}
		testData := []byte("fixture")
		_, _ = r.hash.Write(testData)
		if r.hash.Sum32() != crc32.ChecksumIEEE(testData) {
			t.Fatal("wrong checksum polynomial")
		}
		payload := callback.Reader.(*io.SectionReader)
		underlying, start, size := payload.Outer()
		if underlying != src || payload.Size() != size {
			t.Fatal("wrong payload section source or size")
		}
		descriptor := "none"
		if r.desr != nil {
			section := r.desr.(*io.SectionReader)
			underlying, start, size := section.Outer()
			if underlying != src || section.Size() != size {
				t.Fatal("wrong descriptor section source or size")
			}
			descriptor = fmt.Sprintf("%d %d", start, size)
		}
		return fmt.Sprintf("checksum %d %d %d %s", callback.tag, start, size, descriptor)
	default:
		t.Fatalf("unexpected reader type %T for name %q", r, f.Name)
	}
	return ""
}
