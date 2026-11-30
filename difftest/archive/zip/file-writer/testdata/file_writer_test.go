package zip

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goleanFileWriterFixture struct {
	Mode                 int
	Written              int
	RawCount, Compressed int64
	Prefix, Data         []byte
	Want                 string
}

type goleanWriteFunc func([]byte) (int, error)

func (f goleanWriteFunc) Write(p []byte) (int, error) { return f(p) }

type goleanCompressor struct {
	goleanWriteFunc
	close func() error
}

func (c goleanCompressor) Close() error { return c.close() }

func TestGoLeanFileWriter(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_FILE_WRITER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for row := 0; ; row++ {
		var c goleanFileWriterFixture
		if err := decoder.Decode(&c); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		got := goleanObserveFileWriter(t, c)
		if got != c.Want {
			t.Fatalf("row %d mode %d raw count %d compressed count %d: Go %q, Lean %q", row, c.Mode, c.RawCount, c.Compressed, got, c.Want)
		}
	}
}

func goleanObserveFileWriter(t *testing.T, c goleanFileWriterFixture) string {
	t.Helper()
	writerFailure := errors.New("native writer callback")
	compressorFailure := errors.New("native compressor close callback")
	descriptorFailure := errors.New("native descriptor writer callback")
	newWriter := func() *fileWriter {
		fh := &FileHeader{CRC32: 17, CompressedSize: 18, UncompressedSize: 19, CompressedSize64: uint64(c.Compressed) ^ 1, UncompressedSize64: uint64(c.RawCount) ^ 2, ReaderVersion: 22}
		if c.Mode&4 != 0 {
			fh.Flags = 8
		}
		w := &fileWriter{
			header:    &header{FileHeader: fh, raw: c.Mode&2 != 0},
			closed:    c.Mode&1 != 0,
			crc32:     crc32.NewIEEE(),
			rawCount:  &countWriter{count: c.RawCount},
			compCount: &countWriter{},
		}
		w.crc32.Write(c.Prefix)
		return w
	}
	w := newWriter()
	writeCalls := 0
	observeWrite := func(which int) goleanWriteFunc {
		return func(p []byte) (int, error) {
			if writeCalls != 0 || !bytes.Equal(p, c.Data) || w.closed {
				t.Fatal("unexpected write callback")
			}
			writeCalls = which
			wantCRC := crc32.ChecksumIEEE(c.Prefix)
			if which == 2 {
				wantCRC = crc32.Update(wantCRC, crc32.IEEETable, c.Data)
			}
			if w.crc32.Sum32() != wantCRC || w.rawCount.count != c.RawCount {
				t.Fatal("unexpected state during write callback")
			}
			if c.Mode&8 != 0 {
				return c.Written, writerFailure
			}
			return c.Written, nil
		}
	}
	w.zipw = observeWrite(1)
	w.rawCount.w = observeWrite(2)
	n, err := w.Write(c.Data)
	writeError := 0
	if err == writerFailure {
		writeError = 2
	} else if err != nil {
		if err.Error() != "zip: write to closed file" {
			t.Fatal(err)
		}
		writeError = 1
	}
	if w.closed != (c.Mode&1 != 0) {
		t.Fatal("Write changed closed state")
	}
	write := fmt.Sprintf("%d:%d:%d:%d:%d", n, writeError, uint64(w.rawCount.count), w.crc32.Sum32(), writeCalls)
	w = newWriter()
	compressorCalls := 0
	packet := "none"
	w.zipw = goleanWriteFunc(func(p []byte) (int, error) {
		if packet != "none" || !w.closed {
			t.Fatal("unexpected descriptor callback")
		}
		fields := make([]string, len(p))
		for i, b := range p {
			fields[i] = strconv.Itoa(int(b))
		}
		packet = strings.Join(fields, ",")
		if c.Mode&32 != 0 {
			return 0, descriptorFailure
		}
		return len(p), nil
	})
	w.comp = goleanCompressor{close: func() error {
		if !w.closed || packet != "none" {
			t.Fatal("unexpected state during compressor close")
		}
		compressorCalls++
		w.compCount.count = c.Compressed
		if c.Mode&16 != 0 {
			return compressorFailure
		}
		return nil
	}}
	err = w.close()
	if !w.closed {
		t.Fatal("close left file open")
	}
	closeError := 0
	switch err {
	case nil:
	case compressorFailure:
		closeError = 2
	case descriptorFailure:
		closeError = 3
	default:
		if err.Error() != "zip: file closed twice" {
			t.Fatal(err)
		}
		closeError = 1
	}
	h := w.FileHeader
	closed := 0
	if w.closed {
		closed = 1
	}
	return fmt.Sprintf("%s|%d:%d:%d:%d:%d:%d:%d:%d:%d:%s", write, closed, closeError, compressorCalls, h.CRC32, h.CompressedSize, h.UncompressedSize, h.CompressedSize64, h.UncompressedSize64, h.ReaderVersion, packet)
}
